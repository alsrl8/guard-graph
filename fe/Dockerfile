FROM node:18-alpine

WORKDIR /app

COPY package*.json ./

RUN npm install

COPY ../../../Users/songmingi/Downloads/files .

EXPOSE 3000

CMD ["npm", "start"]
