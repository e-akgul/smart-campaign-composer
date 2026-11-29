# Web image: the Vue SPA built with Vite and served by nginx as a non-root user.
# Base images are pinned by multi-arch index digest (amd64 + arm64).
ARG NODE_IMAGE=node:26.13.1-alpine3.24@sha256:6bd9ab43c0ec0190ca7b2d193906cb8b7edf6e7f4afa43ddeccd6452710bffb5
ARG NGINX_IMAGE=nginx:1.30.8-alpine3.24@sha256:8eb04fe3b385090e9aa02961f77398ad09b6bf33ab07f6669a5bb7acce22c0d3

FROM ${NODE_IMAGE} AS deps
ENV npm_config_update_notifier=false
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund

FROM deps AS source
COPY . .

FROM source AS test
CMD ["npm", "run", "test:ci"]

FROM source AS lint
CMD ["npm", "run", "lint:ci"]

FROM source AS build
RUN npm run build

# Own nginx.conf (non-root, /tmp paths, port 8080). The image's entrypoint
# scripts are bypassed because they write into /etc/nginx/conf.d.
FROM ${NGINX_IMAGE} AS runtime
RUN rm -f /etc/nginx/conf.d/default.conf
COPY nginx/nginx.conf /etc/nginx/nginx.conf
COPY --from=build /app/dist /usr/share/nginx/html
RUN nginx -t && rm -rf /tmp/*
USER 101:101
EXPOSE 8080
ENTRYPOINT ["nginx", "-g", "daemon off;"]
