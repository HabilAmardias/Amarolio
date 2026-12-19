FROM node:24-alpine AS builder

WORKDIR /app
RUN npm install --global pnpm@11.28.5

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile

COPY . .
RUN pnpm run build

FROM node:24-alpine AS runner

WORKDIR /app

ENV NODE_ENV=production
ENV HOST=0.0.0.0
ENV PORT=3000

COPY --from=builder --chown=node:node /app/build ./build
COPY --from=builder --chown=node:node /app/package.json ./package.json

# The build context can contain restrictive host file modes (for example 0600).
# Make the runtime-owned bundle and package metadata readable by the node user.
RUN chmod -R a+rX /app/build && chmod 0644 /app/package.json

USER node

EXPOSE 3000

CMD ["node", "build"]
