# Etapa de build
FROM node:22-alpine AS build
WORKDIR /app

COPY package*.json ./
RUN npm install

COPY . .

RUN npm run build

# Etapa de producción
FROM nginx:stable-alpine
COPY --from=build /app/dist /usr/share/nginx/html
COPY ./nginx.conf /etc/nginx/conf.d/default.conf
COPY ./certs/localhost.crt /etc/nginx/certs/localhost.crt
COPY ./certs/localhost.key /etc/nginx/certs/localhost.key
EXPOSE 443
CMD ["nginx", "-g", "daemon off;"]
