FROM node:24-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
ARG VITE_VAPID_PUBLIC_KEY
ENV VITE_VAPID_PUBLIC_KEY=$VITE_VAPID_PUBLIC_KEY
ENV VITE_API_MODE=real
ENV VITE_ENABLE_QUERY_DEVTOOLS=false
RUN npm run build && rm -f dist/mockServiceWorker.js
RUN test ! -f dist/mockServiceWorker.js && ! grep -rl 'Mock Service Worker' dist/assets

FROM caddy:2-alpine
COPY deploy/frontend.Caddyfile /etc/caddy/Caddyfile
COPY --from=build /app/dist /srv
EXPOSE 8080
