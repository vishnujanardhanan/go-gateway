#!/bin/bash

set -e

echo "🚀 Deploying API Gateway to EC2..."

# Update system
sudo yum update -y

# Install Go
sudo yum install -y golang

# Create app directory
sudo mkdir -p /opt/api-gateway
sudo chown ec2-user:ec2-user /opt/api-gateway
cd /opt/api-gateway

# Copy application files (you would upload your code here)
# For now, create a simple test file
cat > main.go << 'EOF'
// Your main.go content here
EOF

# Create environment file
sudo cat > /etc/api-gateway.conf << EOF
PORT=8080
AZURE_TENANT_ID=your-tenant-id
GATEWAY_CLIENT_ID=your-api-gateway-client-id
AWS_LAMBDA_URL=https://your-lambda.execute-api.us-east-1.amazonaws.com/prod
AWS_LAMBDA_API_KEY=your-lambda-api-key
AZURE_FUNCTION_URL=https://your-function.azurewebsites.net/api
AZURE_FUNCTION_KEY=your-function-key
EOF

# Build application
go mod init api-gateway
go mod tidy
go build -o api-gateway .

# Create systemd service
sudo cat > /etc/systemd/system/api-gateway.service << EOF
[Unit]
Description=API Gateway behind ALB
After=network.target

[Service]
Type=simple
User=ec2-user
WorkingDirectory=/opt/api-gateway
EnvironmentFile=/etc/api-gateway.conf
ExecStart=/opt/api-gateway/api-gateway
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF

# Enable and start service
sudo systemctl daemon-reload
sudo systemctl enable api-gateway
sudo systemctl start api-gateway

# Check status
echo "📊 Service status:"
sudo systemctl status api-gateway --no-pager

echo "✅ Deployment complete! Gateway running on port 8080"
echo "📝 Register this instance with your ALB target group"