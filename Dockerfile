FROM node:lts-alpine

WORKDIR /usr/src/app

# Copy package.json & package-lock.json
COPY package*.json ./

# Install all dependencies (dev + prod)
RUN npm ci

# Copy rest of the app
COPY . .

# Expose the port Vite uses
EXPOSE 3000

# Start in dev mode
CMD ["npm", "run", "dev"]
