# The early-2020 lockfile pins @babel/helper-compilation-targets 7.8.3, whose "exports"
# field Node >= 12.17 rejects, so build on the Node of that time.
FROM node:12.16-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
# --ignore-scripts: firebase@7 pulls in grpc, a native module only its Node build uses.
RUN npm ci --no-audit --no-fund --ignore-scripts
COPY . .
ARG VUE_APP_DEMO_MODE=false
ARG VUE_APP_FB_APP_ID=
ENV VUE_APP_DEMO_MODE=$VUE_APP_DEMO_MODE VUE_APP_FB_APP_ID=$VUE_APP_FB_APP_ID
RUN npm run build

FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html
