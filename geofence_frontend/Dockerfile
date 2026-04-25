FROM node:20-alpine AS build

WORKDIR /app

COPY package*.json ./
RUN npm ci

COPY . .

ARG VITE_BACKEND_BASE_URL=/api
ARG VITE_ALERT_BASE_URL=/alerts-api
ARG VITE_ALERT_WS_URL=

ENV VITE_BACKEND_BASE_URL=$VITE_BACKEND_BASE_URL
ENV VITE_ALERT_BASE_URL=$VITE_ALERT_BASE_URL
ENV VITE_ALERT_WS_URL=$VITE_ALERT_WS_URL

RUN npm run build

FROM nginx:1.27-alpine AS runtime

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]