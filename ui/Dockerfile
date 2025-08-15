FROM node:18-alpine

WORKDIR /app

# Install system dependencies
RUN apk add --no-cache \
    wget \
    netcat-openbsd

# Copy package files
COPY package*.json ./

# Install dependencies
RUN npm install --production

# Copy application files
COPY . .

# Create non-root user
RUN addgroup -g 1001 -S nodejs && \
    adduser -S slim -u 1001

# Change ownership of the app directory
RUN chown -R slim:nodejs /app
USER slim

# Expose port
EXPOSE 3000

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:3000/health || exit 1

# Start the application
CMD ["npm", "start"]