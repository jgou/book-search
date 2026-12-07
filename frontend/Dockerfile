FROM node:22-alpine AS builder

WORKDIR /app

COPY src/package*.json ./
RUN npm ci
COPY src/ .
RUN npm run build -- --configuration production


FROM nginx:alpine

# Remove the default Nginx static assets
RUN rm -rf /usr/share/nginx/html/*

# Put the config in /etc/nginx/templates/ so nginx's entrypoint runs envsubst on startup
COPY nginx/nginx.conf /etc/nginx/templates/default.conf.template

# Default fallback in case BACKEND_URL isn't passed at runtime
ENV BACKEND_URL=http://localhost:8080

COPY --from=builder /app/dist/frontend/browser /usr/share/nginx/html
EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]