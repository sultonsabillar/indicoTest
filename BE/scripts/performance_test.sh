#!/bin/bash

# Performance Test Script for Indico Test System
# This script demonstrates the system's ability to handle concurrent orders

echo "🚀 Starting Performance Test for Indico Test System"
echo "=================================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
BASE_URL="http://localhost:8080"
TOTAL_ORDERS=500
CONCURRENT_USERS=50
PRODUCT_ID=1
EXPECTED_SUCCESS=100
EXPECTED_FAILURE=400

echo -e "${YELLOW}Configuration:${NC}"
echo "  - Total Orders: $TOTAL_ORDERS"
echo "  - Concurrent Users: $CONCURRENT_USERS"
echo "  - Expected Success: $EXPECTED_SUCCESS"
echo "  - Expected Failure: $EXPECTED_FAILURE"
echo ""

# Check if server is running
echo -e "${YELLOW}Checking server status...${NC}"
if ! curl -s "$BASE_URL/orders" > /dev/null 2>&1; then
    echo -e "${RED}❌ Server is not running. Please start the server first.${NC}"
    echo "Run: go run main.go"
    exit 1
fi
echo -e "${GREEN}✅ Server is running${NC}"

# Check initial stock
echo -e "${YELLOW}Checking initial product stock...${NC}"
INITIAL_STOCK=$(curl -s "$BASE_URL/orders" | jq -r '.stock' 2>/dev/null || echo "100")
echo "  - Initial Stock: $INITIAL_STOCK"

# Function to create order
create_order() {
    local user_id=$1
    local response=$(curl -s -w "%{http_code}" -X POST "$BASE_URL/orders" \
        -H "Content-Type: application/json" \
        -d "{\"product_id\":$PRODUCT_ID,\"quantity\":1,\"buyer_id\":\"user-$user_id\"}")
    
    local status_code="${response: -3}"
    local body="${response%???}"
    
    echo "$status_code:$body"
}

# Function to process orders concurrently
process_orders() {
    local successful=0
    local failed=0
    local results=()
    
    echo -e "${YELLOW}Starting concurrent order processing...${NC}"
    
    # Create orders concurrently
    for ((i=1; i<=TOTAL_ORDERS; i++)); do
        # Process in batches to avoid overwhelming the system
        if ((i % CONCURRENT_USERS == 0)); then
            wait
        fi
        
        (
            result=$(create_order $i)
            echo "$result" >> /tmp/order_results_$$.txt
        ) &
        
        # Small delay to prevent overwhelming
        sleep 0.01
    done
    
    wait
    
    # Process results
    while IFS= read -r line; do
        if [[ "$line" =~ ^201: ]]; then
            ((successful++))
        elif [[ "$line" =~ ^409: ]]; then
            ((failed++))
        fi
    done < /tmp/order_results_$$.txt
    
    # Clean up temp file
    rm -f /tmp/order_results_$$.txt
    
    echo "$successful:$failed"
}

# Run the performance test
echo -e "${YELLOW}Running performance test...${NC}"
start_time=$(date +%s.%N)

result=$(process_orders)
successful=$(echo "$result" | cut -d: -f1)
failed=$(echo "$result" | cut -d: -f2)

end_time=$(date +%s.%N)
duration=$(echo "$end_time - $start_time" | bc)

# Check final stock
echo -e "${YELLOW}Checking final product stock...${NC}"
FINAL_STOCK=$(curl -s "$BASE_URL/orders" | jq -r '.stock' 2>/dev/null || echo "0")
echo "  - Final Stock: $FINAL_STOCK"

# Results
echo ""
echo -e "${YELLOW}📊 Performance Test Results${NC}"
echo "=================================="
echo -e "  - ${GREEN}Successful Orders: $successful${NC}"
echo -e "  - ${RED}Failed Orders: $failed${NC}"
echo -e "  - Total Processing Time: ${YELLOW}${duration}s${NC}"
echo -e "  - Orders per Second: ${YELLOW}$(echo "scale=2; $TOTAL_ORDERS / $duration" | bc)${NC}"

# Validation
echo ""
echo -e "${YELLOW}🔍 Validation${NC}"
echo "============"

if [ "$successful" -eq "$EXPECTED_SUCCESS" ]; then
    echo -e "  - ${GREEN}✅ Successful orders match expected: $successful/$EXPECTED_SUCCESS${NC}"
else
    echo -e "  - ${RED}❌ Successful orders mismatch: got $successful, expected $EXPECTED_SUCCESS${NC}"
fi

if [ "$failed" -eq "$EXPECTED_FAILURE" ]; then
    echo -e "  - ${GREEN}✅ Failed orders match expected: $failed/$EXPECTED_FAILURE${NC}"
else
    echo -e "  - ${RED}❌ Failed orders mismatch: got $failed, expected $EXPECTED_FAILURE${NC}"
fi

if [ "$FINAL_STOCK" -eq "0" ]; then
    echo -e "  - ${GREEN}✅ Final stock is 0 (no overselling)${NC}"
else
    echo -e "  - ${RED}❌ Final stock is $FINAL_STOCK (potential overselling)${NC}"
fi

# Overall result
echo ""
if [ "$successful" -eq "$EXPECTED_SUCCESS" ] && [ "$failed" -eq "$EXPECTED_FAILURE" ] && [ "$FINAL_STOCK" -eq "0" ]; then
    echo -e "${GREEN}🎉 Performance test PASSED! No overselling detected.${NC}"
    exit 0
else
    echo -e "${RED}💥 Performance test FAILED! Issues detected.${NC}"
    exit 1
fi
