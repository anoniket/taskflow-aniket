# syntax=docker/dockerfile:1.7

# ============================================================================
# Stage 1: Build the static site with Node
# ============================================================================
FROM node:22-alpine AS builder

# Vite bakes VITE_* env vars into the bundle at BUILD time, not runtime.
# Pass VITE_API_URL via --build-arg or docker-compose build.args.
ARG VITE_API_URL
ENV VITE_API_URL=$VITE_API_URL

WORKDIR /build

# Cache dependencies in a separate layer
COPY package.json package-lock.json ./
RUN npm ci

# Copy source and build
COPY . .
RUN npm run build

# ============================================================================
# Stage 2: Serve the static dist/ via nginx
# ============================================================================
FROM nginx:1.27-alpine

COPY --from=builder /build/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80
