# Browser test image (R57, D27): Playwright with its browsers, pinned by
# multi-arch index digest (amd64 + arm64). The @playwright/test version in
# package.json must match the image tag.
ARG PLAYWRIGHT_IMAGE=mcr.microsoft.com/playwright:v1.65.1-noble@sha256:1507cbfc550a63a6b7396791ca4f00df17beb56342d2447b3f106c306f525579

FROM ${PLAYWRIGHT_IMAGE} AS e2e
ENV npm_config_update_notifier=false
WORKDIR /e2e
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .
# The test code is type-checked before it runs (Playwright only strips types).
RUN npx tsc --noEmit
# scripts/e2e.sh runs it as the host user, so results and screenshots on a
# mounted directory belong to them; pwuser is the image's unprivileged user.
USER pwuser
CMD ["npx", "playwright", "test"]
