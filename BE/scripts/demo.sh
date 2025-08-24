#!/bin/bash

# Demo Script for Indico Test System
# This script demonstrates the key features of the system

echo "🎯 Indico Test System Demo"
echo "=========================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

BASE_URL="http://localhost:8080"

# Function to check server status
check_server() {
    echo -e "${YELLOW}🔍 Checking server status...${NC}"
    if curl -s "$BASE_URL/orders" > /dev/null 2>&1; then
        echo -e "${GREEN}✅ Server is running on $BASE_URL${NC}"
        return 0
    else
        echo -e "${RED}❌ Server is not running. Please start the server first.${NC}"
        echo "Run: go run main.go"
        return 1
    fi
}

# Function to create a settlement job
create_settlement_job() {
    echo -e "${YELLOW}📊 Creating settlement job...${NC}"
    response=$(curl -s -X POST "$BASE_URL/jobs/settlement" \
        -H "Content-Type: application/json")
    
    job_id=$(echo "$response" | jq -r '.job_id' 2>/dev/null)
    if [ "$job_id" != "null" ] && [ "$job_id" != "" ]; then
        echo -e "${GREEN}✅ Settlement job created: $job_id${NC}"
        echo "$job_id"
    else
        echo -e "${RED}❌ Failed to create settlement job${NC}"
        echo ""
    fi
}

# Function to monitor job progress
monitor_job() {
    local job_id=$1
    echo -e "${YELLOW}📈 Monitoring job progress: $job_id${NC}"
    
    for i in {1..30}; do
        response=$(curl -s "$BASE_URL/jobs/$job_id")
        status=$(echo "$response" | jq -r '.status' 2>/dev/null)
        progress=$(echo "$response" | jq -r '.progress' 2>/dev/null)
        processed=$(echo "$response" | jq -r '.processed' 2>/dev/null)
        total=$(echo "$response" | jq -r '.total' 2>/dev/null)
        
        if [ "$status" = "COMPLETED" ]; then
            echo -e "${GREEN}✅ Job completed!${NC}"
            download_url=$(echo "$response" | jq -r '.download_url' 2>/dev/null)
            echo -e "${BLUE}📥 Download URL: $download_url${NC}"
            break
        elif [ "$status" = "FAILED" ]; then
            error=$(echo "$response" | jq -r '.error' 2>/dev/null)
            echo -e "${RED}❌ Job failed: $error${NC}"
            break
        elif [ "$status" = "RUNNING" ]; then
            echo -e "${YELLOW}🔄 Progress: ${progress}% (${processed}/${total})${NC}"
        else
            echo -e "${BLUE}⏳ Status: $status${NC}"
        fi
        
        sleep 2
    done
}

# Function to demonstrate order creation
demo_orders() {
    echo -e "${YELLOW}🛒 Demonstrating order creation...${NC}"
    
    # Create a few orders
    for i in {1..5}; do
        echo -e "${BLUE}Creating order $i...${NC}"
        response=$(curl -s -X POST "$BASE_URL/orders" \
            -H "Content-Type: application/json" \
            -d "{\"product_id\":1,\"quantity\":1,\"buyer_id\":\"demo-user-$i\"}")
        
        if echo "$response" | grep -q "Order created successfully"; then
            echo -e "${GREEN}✅ Order $i created successfully${NC}"
        else
            echo -e "${RED}❌ Order $i failed${NC}"
        fi
        
        sleep 0.5
    done
    
    # Try to get an order
    echo -e "${BLUE}📋 Retrieving order details...${NC}"
    order_response=$(curl -s "$BASE_URL/orders/1")
    if echo "$order_response" | grep -q "order"; then
        echo -e "${GREEN}✅ Order details retrieved${NC}"
    else
        echo -e "${RED}❌ Failed to retrieve order details${NC}"
    fi
}

# Function to demonstrate job cancellation
demo_job_cancellation() {
    local job_id=$1
    echo -e "${YELLOW}🚫 Demonstrating job cancellation...${NC}"
    
    # Wait a bit for job to start
    sleep 3
    
    # Try to cancel the job
    cancel_response=$(curl -s -X POST "$BASE_URL/jobs/$job_id/cancel")
    if echo "$cancel_response" | grep -q "cancelled successfully"; then
        echo -e "${GREEN}✅ Job cancelled successfully${NC}"
    else
        echo -e "${RED}❌ Failed to cancel job${NC}"
    fi
}

# Main demo flow
main() {
    echo -e "${BLUE}Starting demo...${NC}"
    echo ""
    
    # Check server
    if ! check_server; then
        exit 1
    fi
    
    echo ""
    
    # Demo 1: Order Management
    echo -e "${BLUE}🎯 Demo 1: Order Management${NC}"
    echo "================================"
    demo_orders
    
    echo ""
    
    # Demo 2: Settlement Job
    echo -e "${BLUE}🎯 Demo 2: Settlement Job Processing${NC}"
    echo "=========================================="
    job_id=$(create_settlement_job)
    
    if [ -n "$job_id" ]; then
        echo ""
        echo -e "${BLUE}🎯 Demo 3: Job Monitoring${NC}"
        echo "================================"
        monitor_job "$job_id"
        
        echo ""
        echo -e "${BLUE}🎯 Demo 4: Job Cancellation${NC}"
        echo "================================="
        demo_job_cancellation "$job_id"
    fi
    
    echo ""
    echo -e "${GREEN}🎉 Demo completed!${NC}"
    echo ""
    echo -e "${YELLOW}Next steps:${NC}"
    echo "  - Run performance test: ./scripts/performance_test.sh"
    echo "  - Check test coverage: go test -cover"
    echo "  - View logs for detailed information"
}

# Run demo
main


