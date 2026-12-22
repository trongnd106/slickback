# BSmart frontend — React 18 + Vite build served by nginx.
# Build from the app/ directory:
#   docker build -t bsmart-app ./app

FROM node:22-alpine AS build

WORKDIR /src
RUN corepack enable

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile

COPY . .
# Same-origin: nginx proxies /api/ and /downloads/ to the service server.
ARG VITE_API_BASE=
ENV VITE_API_BASE=${VITE_API_BASE}
RUN pnpm build

FROM nginx:1.27-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html

EXPOSE 80
