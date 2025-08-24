# 🧪 Tests Directory

Folder ini berisi semua file test untuk Indico Test System.

## 📁 File Test

### **1. `order_test.go`**
- **Fungsi**: Test untuk order management system
- **Key Test**: `TestConcurrentOrdering` - membuktikan NO OVERSELLING
- **Scenario**: 500 concurrent orders ke product dengan stock 100
- **Expected**: 100 berhasil, 400 gagal (OUT_OF_STOCK)

### **2. `integration_test.go`**
- **Fungsi**: Integration tests untuk seluruh sistem
- **Coverage**: Database, services, handlers
- **Setup**: Database initialization, cleanup

### **3. `system_test.go`**
- **Fungsi**: System-level tests
- **Coverage**: End-to-end functionality
- **Performance**: Load testing scenarios

## 🚀 Cara Run Tests

### **Run Semua Tests**
```bash
# Dari root directory (BE/)
go test ./tests/...

# Atau dari tests/ directory
cd tests/
go test -v
```

### **Run Specific Test**
```bash
# Test concurrent ordering (key test)
go test -v -run TestConcurrentOrdering

# Test integration
go test -v -run TestIntegration

# Test system
go test -v -run TestSystem
```

### **Run dengan Coverage**
```bash
go test -cover ./tests/...
go test -coverprofile=coverage.out ./tests/...
```

## 🎯 Key Test: Concurrent Ordering

**Test yang membuktikan sistem thread-safe:**

```bash
go test -v -run TestConcurrentOrdering
```

**Expected Results:**
- ✅ **500 concurrent orders** ke product dengan stock 100
- ✅ **Exactly 100 succeed** (stock tersedia)
- ✅ **Exactly 400 fail** dengan OUT_OF_STOCK error
- ✅ **Final stock: 0** (perfect accuracy - no overselling)

## 📊 Test Categories

### **Unit Tests**
- Individual component testing
- Mock dependencies
- Fast execution

### **Integration Tests**
- Component interaction testing
- Database integration
- Service layer testing

### **System Tests**
- End-to-end functionality
- Performance validation
- Load testing

## 🔧 Test Configuration

### **Environment Variables**
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=password
export DB_NAME=indico_test
```

### **Database Setup**
```bash
# Start test database
docker-compose up -d

# Run tests
go test ./tests/...
```

## 📈 Performance Testing

### **Load Test Scripts**
```bash
# Dari root directory
./scripts/performance_test.sh
./scripts/showcase.sh
```

### **Manual Load Testing**
```bash
# Test dengan custom parameters
go test -v -run TestLoadTest -timeout 10m
```

## 🚨 Troubleshooting

### **Common Test Issues**

#### 1. **Database Connection Failed**
```bash
# Check if PostgreSQL is running
docker-compose ps

# Restart database
docker-compose restart postgres
```

#### 2. **Test Timeout**
```bash
# Increase timeout for long-running tests
go test -v -timeout 10m ./tests/...
```

#### 3. **Permission Issues**
```bash
# Make scripts executable
chmod +x ../scripts/*.sh
```

## 🎯 Test Success Criteria

### **Order Management**
- ✅ No overselling under any concurrency scenario
- ✅ Data integrity maintained
- ✅ Proper error handling

### **Settlement Processing**
- ✅ Job creation and processing
- ✅ Progress tracking
- ✅ CSV export functionality

### **System Performance**
- ✅ Handle 500+ concurrent orders
- ✅ Process 1M+ transactions
- ✅ Memory stability

## 📝 Adding New Tests

### **Test File Structure**
```go
package tests

import (
    "testing"
    "indico-test/internal/services"
)

func TestNewFeature(t *testing.T) {
    // Test implementation
}
```

### **Test Naming Convention**
- `TestFunctionName` - untuk unit tests
- `TestIntegration_Feature` - untuk integration tests
- `TestSystem_Scenario` - untuk system tests

**🎯 Goal**: Semua tests pass dan membuktikan sistem thread-safe dengan 500+ concurrent orders!

**📚 Dokumentasi Lengkap**: Lihat `README.md` di root directory untuk panduan lengkap sistem.
