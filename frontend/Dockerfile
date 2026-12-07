FROM node:24.18.0 AS build

WORKDIR /app
COPY package*.json ./

RUN npm install

COPY . .


RUN npm run build

#EXPOSE 3000

#CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0", "--port", "3000", "--mode", "devnetwork"]

# second stage
FROM nginx:alpine

COPY --from=build /app/dist /usr/share/nginx/html

COPY nginx.conf /etc/nginx/conf.d/default.conf

#EXPOSE 80

#CMD ["nginx", "-g", "daemon off;"]