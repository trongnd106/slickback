// Package generator builds deterministic, seeded worksheets that satisfy the
// SKILL.md checklist. Generation is seeded so re-generate yields a different
// combination while staying reproducible; the validator decides whether the
// result is valid.
//
// Performance: every per-step decision is O(1). A step's validity only depends
// on (x, b, technique) and on whether A/B fall in a digit range, so the valid B
// values for a given A are a single arithmetic progression modulo 10 and are
// sampled directly instead of scanning all 1..999 candidates.
package generator

import (
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"time"

	"bsmart/service/internal/curriculum"
	"bsmart/service/internal/model"
	"bsmart/service/internal/notes"
	"bsmart/service/internal/params"
	"bsmart/service/internal/validator"
)

const preferredOpBonus = 25.0

// Default operand-count weights over 20 exercises: k = 2..5 → 6, 6, 4, 4.
var baseKWeights = []int{6, 6, 4, 4}

// Default digit weights over 20 exercises: d = 1..3 → 5, 9, 6.
var baseDWeights = []int{5, 9, 6}

// distributeCounts splits n items proportionally to weights (largest
// remainder, ties broken by order) and always sums to n.
func distributeCounts(n int, weights []int) []int {
	out := make([]int, len(weights))
	total := 0
	for _, w := range weights {
		total += w
	}
	if total == 0 || n <= 0 {
		return out
	}
	assigned := 0
	for i, w := range weights {
		out[i] = n * w / total
		assigned += out[i]
	}
	rem := n - assigned
	if rem > 0 {
		order := make([]int, len(weights))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(a, b int) bool {
			return (n*weights[order[a]])%total > (n*weights[order[b]])%total
		})
		for k := 0; rem > 0; k++ {
			out[order[k%len(order)]]++
			rem--
		}
	}
	return out
}

// expandMix turns per-value counts into a shuffled-ready slice of length n.
func expandMix(counts []int, base, n int) []int {
	out := make([]int, 0, n)
	for i, c := range counts {
		for j := 0; j < c; j++ {
			out = append(out, base+i)
		}
	}
	for len(out) < n {
		out = append(out, base)
	}
	return out[:n]
}

// applyKDOptions reshapes the default operand-count / digit-count weights from
// the note/params; result[i] is the number of exercises with value base+i.
func applyKDOptions(opts notes.Options) ([]int, []int) {
	n := opts.Count
	if n == 0 {
		n = params.DefaultCount
	}
	kCounts := distributeCounts(n, baseKWeights)
	dCounts := distributeCounts(n, baseDWeights)

	lo, hi := opts.OperandMin(), opts.OperandMax()
	if lo != 0 || hi != 0 {
		if lo == 0 {
			lo = 2
		}
		if hi == 0 {
			hi = 5
		}
		total := 0
		for i := range kCounts {
			if 2+i < lo || 2+i > hi {
				kCounts[i] = 0
			}
			total += kCounts[i]
		}
		if total == 0 {
			kCounts[params.ClampInt(lo, 2, 5)-2] = n
		} else if total != n {
			// Keep the requested total after dropping disallowed sizes.
			kCounts = distributeCounts(n, kCounts)
		}
	}
	if len(opts.Digits) > 0 {
		allowed := map[int]bool{}
		for _, d := range opts.Digits {
			allowed[d] = true
		}
		total := 0
		for i := range dCounts {
			if !allowed[1+i] {
				dCounts[i] = 0
			}
			total += dCounts[i]
		}
		if total == 0 {
			dCounts[params.ClampInt(opts.Digits[0], 1, 3)-1] = n
		} else if total != n {
			dCounts = distributeCounts(n, dCounts)
		}
	}
	return kCounts, dCounts
}

func digitRange(d int) (int, int) {
	switch d {
	case 1:
		return 1, 9
	case 2:
		return 10, 99
	default:
		return 100, 999
	}
}

// firstWithUnit returns the smallest value >= lo ending in unit.
func firstWithUnit(lo, unit int) int {
	return lo + (unit-lo%10+10)%10
}

// lastWithUnit returns the largest value <= hi ending in unit.
func lastWithUnit(hi, unit int) int {
	return hi - (hi%10-unit+10)%10
}

// Result is the generator output.
type Result struct {
	Scope    curriculum.Scope
	Seed     int64
	Problems []model.Problem
	Issues   []string
	Attempts int
	Notes    []string
}

// minAFor returns the smallest A allowed by the subtraction conditions of the
// canonical table (A ≥ 10 for BL/MIX, A > 10 for BL with b ∈ 2..5).
func minAFor(atom curriculum.Atom) int {
	if atom.Op != '-' {
		return 0
	}
	switch atom.Technique {
	case "BL", "MIX":
		if atom.Technique == "BL" && atom.B >= 2 && atom.B <= 5 {
			return 11
		}
		return 10
	}
	return 0
}

type scoredAtom struct {
	score float64
	atom  curriculum.Atom
	a     int
}

type builder struct {
	rng          *rand.Rand
	scope        curriculum.Scope
	note         notes.Options
	allowedAtoms []curriculum.Atom
	allowedByX   [10][]curriculum.Atom // atoms grouped by x (units digit of the running value)
	usage        map[int]int
	covered      map[int]bool
	seenProblems map[string]bool
	// reqLesson is the lesson the current problem must land on. Coverage
	// planning marks it reached even when a step lands elsewhere, so any step
	// may still use it at no scoring cost; once the problem hits it, extra
	// steps must stop boosting that lesson.
	reqLesson int
	reqHit    bool
}

func newBuilder(rng *rand.Rand, scope curriculum.Scope, note notes.Options) *builder {
	b := &builder{
		rng:          rng,
		scope:        scope,
		note:         note,
		usage:        map[int]int{},
		covered:      map[int]bool{},
		seenProblems: map[string]bool{},
	}
	for _, l := range scope.Lessons() {
		b.allowedAtoms = append(b.allowedAtoms, curriculum.AtomsByLesson[l]...)
		b.usage[l] = 0
	}
	for _, atom := range b.allowedAtoms {
		b.allowedByX[atom.X] = append(b.allowedByX[atom.X], atom)
	}
	return b
}

func (b *builder) noteBonus(atom curriculum.Atom) float64 {
	if b.note.PreferOp == "sub" && atom.Op == '-' {
		return preferredOpBonus
	}
	if b.note.PreferOp == "add" && atom.Op == '+' {
		return preferredOpBonus
	}
	return 0
}

// bWindow returns the aligned [first, last] range (step 10, units digit
// atom.B) of second operands B that make the step valid for the given A.
// For non-final steps the running result must stay a d-digit number and must
// leave a units digit that has an allowed follow-up atom.
func (b *builder) bWindow(atom curriculum.Atom, A, d int, isLast bool) (int, int, bool) {
	blo, bhi := digitRange(d)
	rlo, rhi := blo, bhi
	if isLast {
		rlo, rhi = 1, 999
	} else {
		w := atom.NextUnit()
		if len(b.allowedByX[w]) == 0 {
			return 0, 0, false
		}
	}
	if b.note.AvoidRoundResults && atom.NextUnit() == 0 {
		return 0, 0, false
	}
	var lo, hi int
	if atom.Op == '+' {
		lo = maxInt(blo, rlo-A)
		hi = minInt(bhi, rhi-A)
	} else {
		lo = maxInt(blo, A-rhi)
		hi = minInt(bhi, A-rlo)
	}
	if lo > hi {
		return 0, 0, false
	}
	first := firstWithUnit(lo, atom.B)
	last := lastWithUnit(hi, atom.B)
	if first > last {
		return 0, 0, false
	}
	return first, last, true
}

// pickA samples a valid first operand A for the atom in O(1) expected time.
func (b *builder) pickA(atom curriculum.Atom, d int, isLast bool) (int, bool) {
	lo, hi := digitRange(d)
	lo = maxInt(lo, minAFor(atom))
	if lo > hi {
		return 0, false
	}
	first := firstWithUnit(lo, atom.X)
	last := lastWithUnit(hi, atom.X)
	if first > last {
		return 0, false
	}
	count := (last-first)/10 + 1
	for t := 0; t < 8; t++ {
		a := first + 10*b.rng.Intn(count)
		if _, _, ok := b.bWindow(atom, a, d, isLast); ok {
			return a, true
		}
	}
	for a := first; a <= last; a += 10 {
		if _, _, ok := b.bWindow(atom, a, d, isLast); ok {
			return a, true
		}
	}
	return 0, false
}

// pickB samples uniformly among the valid B values and returns (B, R).
func (b *builder) pickB(atom curriculum.Atom, A, d int, isLast bool) (int, int, bool) {
	first, last, ok := b.bWindow(atom, A, d, isLast)
	if !ok {
		return 0, 0, false
	}
	B := first + 10*b.rng.Intn((last-first)/10+1)
	if atom.Op == '+' {
		return B, A + B, true
	}
	return B, A - B, true
}

// scoreAtom ranks a candidate step; the random jitter gives variety across
// seeds while the big bonuses steer coverage deterministically.
func (b *builder) scoreAtom(atom curriculum.Atom, usedInProblem map[int]bool,
	uncovered map[int]bool, isFirst bool) float64 {
	lesson := atom.Lesson
	score := b.rng.Float64() * 2.0
	if lesson == b.reqLesson && b.reqLesson != 0 && !b.reqHit {
		// The planned target dominates until the problem actually contains it;
		// once hit, extra occurrences fall back to the normal uncovered bonus.
		score += 1000.0
	}
	if !usedInProblem[lesson] {
		score += 40.0
	}
	if uncovered[lesson] {
		if isFirst {
			score += 250.0
		} else {
			score += 120.0
		}
	}
	score += float64(lesson) * 0.4
	score -= float64(b.usage[lesson]) * 5.0
	score += b.noteBonus(atom)
	return score
}

// advanceTarget marks the current planned lesson as reached and moves on to
// the next planned lesson of the same problem, if any.
func (b *builder) advanceTarget(required []int) {
	b.reqHit = true
	for i, l := range required {
		if l == b.reqLesson {
			if i+1 < len(required) {
				b.reqLesson = required[i+1]
				b.reqHit = false
			}
			return
		}
	}
}

func (b *builder) pickFirstAtom(d, k int, firstOp string,
	forcedAtom *curriculum.Atom, uncovered map[int]bool) (curriculum.Atom, int, bool) {
	atoms := b.allowedAtoms
	if forcedAtom != nil {
		atoms = []curriculum.Atom{*forcedAtom}
	}
	candidates := []scoredAtom{}
	for _, atom := range atoms {
		if firstOp != "" && string(atom.Op) != firstOp {
			continue
		}
		a, ok := b.pickA(atom, d, k == 2)
		if !ok {
			continue
		}
		candidates = append(candidates, scoredAtom{
			score: b.scoreAtom(atom, map[int]bool{}, uncovered, true),
			atom:  atom,
			a:     a,
		})
	}
	if len(candidates) == 0 {
		return curriculum.Atom{}, 0, false
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})
	if forcedAtom != nil {
		return candidates[0].atom, candidates[0].a, true
	}
	pool := candidates
	if b.reqLesson != 0 && !b.reqHit {
		// Restrict the pick to the planned target lesson: a uniform pick over
		// the top few scores dilutes the +1000 target bonus.
		forced := make([]scoredAtom, 0, len(candidates))
		for _, c := range candidates {
			if c.atom.Lesson == b.reqLesson {
				forced = append(forced, c)
			}
		}
		if len(forced) > 0 {
			pool = forced
		}
	}
	pick := pool[b.rng.Intn(minInt(5, len(pool)))]
	return pick.atom, pick.a, true
}

func (b *builder) buildProblem(k, d int, required []int, firstOp string,
	mixedOps bool, forcedAtom *curriculum.Atom) *model.Problem {
	nAttempts := 40
	if forcedAtom != nil {
		nAttempts = 12
	}
	uncovered := map[int]bool{}
	for _, l := range b.scope.Lessons() {
		if !b.covered[l] {
			uncovered[l] = true
		}
	}
	for attempt := 0; attempt < nAttempts; attempt++ {
		b.reqLesson = 0
		if len(required) > 0 && attempt%5 != 4 {
			// Four of five attempts steer toward a planned target so the
			// coverage plan is actually followed; the rest keep the natural mix.
			b.reqLesson = required[attempt%len(required)]
			b.reqHit = false
		}
		atom, A, ok := b.pickFirstAtom(d, k, firstOp, forcedAtom, uncovered)
		if !ok {
			return nil
		}
		numbers := []int{A}
		ops := []string{}
		steps := []model.GenStep{}
		lessonsLocal := []int{}
		cur := A
		valid := true
		for stepIdx := 0; stepIdx < k-1; stepIdx++ {
			isLast := stepIdx == k-2
			chosen := atom
			if stepIdx > 0 {
				x := cur % 10
				pool := []scoredAtom{}
				used := map[int]bool{}
				for _, l := range lessonsLocal {
					used[l] = true
				}
				for _, a := range b.allowedByX[x] {
					if _, _, ok := b.bWindow(a, cur, d, isLast); !ok {
						continue
					}
					pool = append(pool, scoredAtom{
						score: b.scoreAtom(a, used, uncovered, false),
						atom:  a,
					})
				}
				if len(pool) == 0 {
					valid = false
					break
				}
				if mixedOps && !isLast && len(ops) > 0 {
					lastOp := ops[len(ops)-1]
					alt := make([]scoredAtom, 0, len(pool))
					for _, p := range pool {
						if string(p.atom.Op) != lastOp {
							alt = append(alt, p)
						}
					}
					if len(alt) > 0 && b.rng.Float64() < 0.75 {
						pool = alt
					}
				}
				sort.SliceStable(pool, func(i, j int) bool {
					return pool[i].score > pool[j].score
				})
				chosen = pool[b.rng.Intn(minInt(4, len(pool)))].atom
			}
			B, R, ok := b.pickB(chosen, cur, d, isLast)
			if !ok {
				valid = false
				break
			}
			ops = append(ops, string(chosen.Op))
			numbers = append(numbers, B)
			steps = append(steps, model.GenStep{
				Step:       stepIdx + 1,
				Op:         string(chosen.Op),
				A:          cur,
				B:          B,
				R:          R,
				X:          cur % 10,
				B_:         B % 10,
				Technique:  chosen.Technique,
				Lesson:     chosen.Lesson,
				LessonName: curriculum.LessonDescription(chosen.Lesson),
			})
			lessonsLocal = append(lessonsLocal, chosen.Lesson)
			if chosen.Lesson == b.reqLesson {
				b.advanceTarget(required)
			}
			cur = R
		}
		if !valid {
			continue
		}
		if !(cur > 0 && cur < 1000) {
			continue
		}
		key := ProblemKey(numbers, ops)
		if b.seenProblems[key] {
			continue
		}
		b.seenProblems[key] = true
		for _, l := range lessonsLocal {
			b.usage[l]++
			b.covered[l] = true
		}
		for _, l := range required {
			// A planned lesson was requested for this problem; even if the
			// steps landed elsewhere, mark it so it is not demanded forever.
			b.covered[l] = true
		}
		opsB := make([]byte, len(ops))
		for i := range ops {
			opsB[i] = ops[i][0]
		}
		covParts := make([]string, 0, len(steps))
		for _, s := range steps {
			covParts = append(covParts, "Bài "+strconv.Itoa(s.Lesson)+" ("+s.Op+" b="+strconv.Itoa(s.B_)+" "+s.Technique+")")
		}
		return &model.Problem{
			Problem:     validator.FormatProblem(numbers, opsB),
			Numbers:     numbers,
			Ops:         ops,
			Steps:       steps,
			FinalResult: cur,
			NumOperands: k,
			NumDigits:   d,
			LessonsUsed: validator.SortedUnique(lessonsLocal),
			Coverage:    strings.Join(covParts, ", "),
		}
	}
	return nil
}

// ProblemKey is the identity of a problem (operands + operators) used for
// duplicate detection and regenerate-avoidance.
func ProblemKey(numbers []int, ops []string) string {
	var b strings.Builder
	for i, n := range numbers {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(n))
	}
	b.WriteByte('|')
	b.WriteString(strings.Join(ops, ","))
	return b.String()
}

// planCoverage returns per-problem list of target lessons (in step order), the
// in-scope lessons, and extra notes.
func planCoverage(scope curriculum.Scope, rng *rand.Rand, ks []int, count int) ([][]int, []int, []string) {
	lessons := scope.Lessons()
	notesOut := []string{}
	n := count
	if n < 1 {
		n = 1
	}
	plan := make([][]int, n)
	L := len(lessons)

	if L <= n {
		base := append([]int(nil), lessons...)
		// newest lessons get an extra repeat: weight the tail
		extra := make([]int, 0, n-L)
		remaining := n - L
		weights := make([]float64, len(lessons))
		denom := L - 1
		if denom < 1 {
			denom = 1
		}
		for i := range lessons {
			weights[i] = 1 + (float64(i)/float64(denom))*2
		}
		// Build the cumulative distribution once instead of re-deriving it per draw.
		cumulative := make([]float64, len(weights))
		total := 0.0
		for i, w := range weights {
			total += w
			cumulative[i] = total
		}
		for remaining > 0 {
			r := rng.Float64() * total
			idx := sort.SearchFloat64s(cumulative, r)
			if idx >= len(lessons) {
				idx = len(lessons) - 1
			}
			extra = append(extra, lessons[idx])
			remaining--
		}
		allTargets := append(base, extra...)
		rng.Shuffle(len(allTargets), func(i, j int) { allTargets[i], allTargets[j] = allTargets[j], allTargets[i] })
		for i, l := range allTargets {
			plan[i] = []int{l}
		}
	} else {
		// L > n: spread lessons across single and multi-step problems;
		// attempt full coverage by packing 2-3 lessons into multi-step rows.
		buckets := make([][]int, n)
		kMix := ks
		if len(kMix) == 0 {
			kMix = expandMix(distributeCounts(n, baseKWeights), 2, n)
		}
		caps := make([]int, n)
		maxCap := 0
		for i := 0; i < n; i++ {
			k := kMix[i%len(kMix)]
			if k == 2 {
				caps[i] = 1
			} else {
				caps[i] = k - 1
			}
			if caps[i] > maxCap {
				maxCap = caps[i]
			}
		}
		// Lessons that a problem starts with can be forced deterministically
		// (the scorer picks the first atom), so prefer putting one of those in
		// every problem; extra targets are reached opportunistically by the
		// step-by-step scorer.
		firstTier := append([]int(nil), lessons...)
		rng.Shuffle(len(firstTier), func(i, j int) { firstTier[i], firstTier[j] = firstTier[j], firstTier[i] })
		for i := 0; i < n && len(firstTier) > 0 && caps[i] >= 1; i++ {
			buckets[i] = append(buckets[i], firstTier[len(firstTier)-1])
			firstTier = firstTier[:len(firstTier)-1]
		}
		for rnd := 0; rnd < maxCap && len(firstTier) > 0; rnd++ {
			for i := 0; i < n && len(firstTier) > 0; i++ {
				if len(buckets[i]) < caps[i] {
					buckets[i] = append(buckets[i], firstTier[len(firstTier)-1])
					firstTier = firstTier[:len(firstTier)-1]
				}
			}
		}
		plan = buckets
		if len(firstTier) > 0 {
			notesOut = append(notesOut, "Phạm vi có "+strconv.Itoa(L)+" bài nhưng đề chỉ "+strconv.Itoa(n)+
				" câu nên không thể phủ hết mọi bài (còn thiếu "+strconv.Itoa(len(firstTier))+" bài).")
		}
	}
	return plan, lessons, notesOut
}

// difficultyKey is a rough difficulty order for "câu khó dần về cuối": more
// operands and more digits dominate; within a tier, steps that need a formula
// (BL/MIX/BN) count more than direct steps.
func difficultyKey(p model.Problem) float64 {
	formulaSteps := 0
	for _, s := range p.Steps {
		if s.Technique == "BL" || s.Technique == "MIX" || s.Technique == "BN" {
			formulaSteps++
		}
	}
	return float64(p.NumDigits*10+p.NumOperands*3) + float64(formulaSteps)*0.5
}

func orderProblems(problems []model.Problem, opts notes.Options) []model.Problem {
	out := append([]model.Problem(nil), problems...)
	if opts.EasyToHard {
		sort.SliceStable(out, func(i, j int) bool {
			return difficultyKey(out[i]) < difficultyKey(out[j])
		})
	} else if opts.HardToEasy {
		sort.SliceStable(out, func(i, j int) bool {
			return difficultyKey(out[i]) > difficultyKey(out[j])
		})
	}
	return out
}

// Generate produces a worksheet for the scope with the given seed (0 means
// derive from the clock).
func Generate(scope curriculum.Scope, seed int64, note notes.Options) Result {
	if seed == 0 {
		seed = time.Now().UnixMilli() % 2000000000
	}
	rng := rand.New(rand.NewSource(seed))
	opts := note
	count := opts.Count
	if count == 0 {
		count = params.DefaultCount
	}
	result := Result{Scope: scope, Seed: seed}
	genNotes := []string{}

	if !scope.SubtractionAllowed() {
		genNotes = append(genNotes,
			"Phạm vi này học sinh chưa học phép trừ (bài 10 trở đi), nên đề chỉ gồm phép cộng "+
				"theo đúng nguyên tắc chỉ ra dạng đã học.")
	}
	// SKILL.md §1.1: a request for 1-digit operands cannot be honored when the
	// scope includes subtraction (BL/MIX need a tens digit, A ≥ 10) or Mix
	// lessons; follow the curriculum rule and tell the teacher.
	if oneDigitRequested(opts) && (scope.SubtractionAllowed() || scopeMixes(scope)) {
		genNotes = append(genNotes,
			"Yêu cầu chỉ dùng số có 1 chữ số không áp dụng được vì phạm vi có phép trừ hoặc dạng Mix "+
				"(cần số có hàng chục), nên các câu đó dùng số có 2 chữ số trở lên theo đúng quy tắc chương trình.")
	}

	kCounts, dCounts := applyKDOptions(opts)
	var problems []model.Problem
	var check validator.WorksheetCheck
	haveCheck := false
	planNotes := []string{}

	const maxAttempts = 30
	for attempt := 0; attempt < maxAttempts; attempt++ {
		result.Attempts = attempt + 1
		if attempt > 0 {
			// each retry uses a fresh rng stream so it tries a different mix
			rng = rand.New(rand.NewSource(seed + int64(attempt)*7919 + 13))
		}
		ks := expandMix(kCounts, 2, count)
		ds := expandMix(dCounts, 1, count)
		rng.Shuffle(len(ks), func(i, j int) { ks[i], ks[j] = ks[j], ks[i] })
		rng.Shuffle(len(ds), func(i, j int) { ds[i], ds[j] = ds[j], ds[i] })
		var plan [][]int
		plan, _, planNotes = planCoverage(scope, rng, ks, count)
		b := newBuilder(rng, scope, opts)
		problems = []model.Problem{}
		failed := false
		hasAdd, hasSub := false, false
		for _, a := range b.allowedAtoms {
			if a.Op == '+' {
				hasAdd = true
			} else {
				hasSub = true
			}
		}
		preferSub := opts.PreferOp == "sub" && hasSub
		preferAdd := opts.PreferOp == "add" && hasAdd
		// Precompute per-problem digit fallbacks instead of rebuilding them per problem.
		dFallbackCache := map[int][]int{}
		digitFallbacks := func(d int) []int {
			if cached, ok := dFallbackCache[d]; ok {
				return cached
			}
			out := []int{d}
			for _, x := range []int{2, 3} {
				if x != d && x > d && !intInSlice(opts.Digits, x) {
					out = append(out, x)
				}
			}
			dFallbackCache[d] = out
			return out
		}
		for i := 0; i < count; i++ {
			k, d := ks[i], ds[i]
			if hasSub && d == 1 {
				d = 2
			}
			targets := plan[i]
			required := targets
			if len(targets) > 0 {
				l := targets[0]
				if l >= 19 && l <= 26 && d == 1 {
					d = 2
				}
			}
			targetOp := byte(0)
			if len(targets) > 0 {
				targetOp = curriculum.LessonOp(targets[0])
			}
			firstOp := ""
			if scope.SubtractionAllowed() {
				if hasAdd && hasSub {
					// Never steer the first operator against the problem's
					// planned target lesson, or coverage collapses.
					if i == 0 {
						firstOp = "+"
					} else if i == 1 {
						firstOp = "-"
					}
					if preferSub && i < steerCount(count) {
						firstOp = "-"
					} else if preferAdd && i < steerCount(count) {
						firstOp = "+"
					}
					if targetOp != 0 && firstOp != "" && firstOp != string(targetOp) {
						// A small custom count has no spare problem to absorb the
						// clash, so only fall back to the scorer's natural choice
						// when there are enough problems to cover the scope.
						if count >= len(scope.Lessons()) {
							firstOp = ""
						} else {
							firstOp = string(targetOp)
						}
					}
				} else if hasSub && !hasAdd {
					firstOp = "-"
				}
			}
			mixed := scope.SubtractionAllowed() && i%3 == 0
			var prob *model.Problem
			// The operator steer is a preference, never at the cost of the
			// required lesson: if forcing it yields nothing, retry unsteered.
			steerTries := []string{firstOp, ""}
			if firstOp == "" {
				steerTries = []string{""}
			}
			for _, steer := range steerTries {
				for _, dTry := range digitFallbacks(d) {
					for kTry := k; kTry >= 2; kTry-- {
						for tries := 0; prob == nil && tries < 4; tries++ {
							prob = b.buildProblem(kTry, dTry, required, steer, mixed, nil)
						}
						if prob != nil {
							break
						}
					}
					if prob != nil {
						break
					}
				}
				if prob != nil {
					break
				}
			}
			if prob == nil {
				failed = true
				break
			}
			problems = append(problems, *prob)
		}
		if failed {
			continue
		}
		problems = orderProblems(problems, opts)
		check = validator.CheckWorksheet(problems, scope, true, count)
		haveCheck = true
		if check.Okay {
			result.Problems = problems
			result.Issues = []string{}
			result.Notes = append(append([]string{}, genNotes...), planNotes...)
			result.Seed = seed
			return result
		}
		// Coverage gap on a curriculum-wide scope: the teacher note made the
		// problem mix too narrow to reach every lesson. Keep the note's other
		// effects (operator bias, order, round-result avoidance) but drop its
		// operand/digit-shape restrictions and retry with the full mix.
		onlyCoverageMissing := len(check.MissingLessons) > 0
		if onlyCoverageMissing {
			for _, issue := range check.Issues {
				if strings.Contains(issue, "câu ") || strings.Contains(issue, "bước ") || strings.Contains(issue, "trùng") {
					onlyCoverageMissing = false
					break
				}
			}
		}
		// With a custom count too small to cover the scope, relaxing the note's
		// shape rules cannot buy coverage, so only do it for the default count.
		if opts.HasShapeRule() && onlyCoverageMissing && count == params.DefaultCount {
			opts = notes.Options{
				PreferOp:          "",
				EasyToHard:        opts.EasyToHard,
				HardToEasy:        opts.HardToEasy,
				AvoidRoundResults: opts.AvoidRoundResults,
			}
			kCounts, dCounts = applyKDOptions(opts)
			genNotes = append(genNotes, "Một phần ghi chú (ưu tiên toán tử / số chữ số / số toán hạng) được nới lỏng để phủ đủ bài học.")
		}
	}
	// last resort: return best-effort with issues
	result.Problems = problems
	if problems == nil {
		result.Problems = []model.Problem{}
	}
	if haveCheck {
		result.Issues = check.Issues
	} else {
		result.Issues = []string{"không sinh được đề hợp lệ"}
	}
	result.Notes = append(append([]string{}, genNotes...), planNotes...)
	return result
}

// oneDigitRequested reports whether the only allowed digit count is 1.
func oneDigitRequested(opts notes.Options) bool {
	return len(opts.Digits) == 1 && opts.Digits[0] == 1
}

// scopeMixes reports whether the scope includes any Mix lesson (19-26).
func scopeMixes(scope curriculum.Scope) bool {
	return scope.End >= 19
}

// steerCount is how many of the problems should start with the preferred operator.
func steerCount(count int) int {
	return maxInt(1, (count*6+5)/10)
}

func intInSlice(vals []int, v int) bool {
	for _, x := range vals {
		if x == v {
			return true
		}
	}
	return false
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
