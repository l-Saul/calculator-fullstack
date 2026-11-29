# syntax=docker/dockerfile:1

# Image of the web app. nginx serves the built files and forwards /api to
# the API service. API_UPSTREAM sets where the API runs. The runtime stage
# runs as a non-root user.

FROM node:26-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM nginxinc/nginx-unprivileged:alpine
COPY nginx/default.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /src/dist /usr/share/nginx/html
ENV API_UPSTREAM=http://api:7341
EXPOSE 7340
