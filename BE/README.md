# 🚀 DEVELOPER GUIDE - Indico Test System
## Panduan Lengkap untuk Developer

> **🎯 Tujuan**: Sistem order management & settlement yang thread-safe dengan 500+ concurrent orders tanpa overselling

## 📋 DAFTAR ISI
1. [Apa yang Dibuat](#apa-yang-dibuat)
2. [Setup Cepat (5 Menit)](#setup-cepat-5-menit)
3. [Arsitektur Sistem](#arsitektur-sistem)
4. [Cara Kerja](#cara-kerja)
5. [API Endpoints](#api-endpoints)
6. [Testing & Validasi](#testing--validasi)
7. [Struktur Project](#struktur-project)
8. [Troubleshooting](#troubleshooting)
9. [FAQ](#faq)

## 🎯 APA YANG DIBUAT

### **Sistem Order Management & Settlement**
- ✅ **Thread-safe stock management** - Mencegah overselling dengan 500+ concurrent orders
- ✅ **Background job processing** - Settlement jobs dengan channels & workers
- ✅ **High-performance** - Handle 1M+ transactions dengan batch processing
- ✅ **Clean architecture** - Repository pattern, service layer, proper separation

### **Key Achievement: NO OVERSELLING**
```
Test: 500 concurrent orders ke product dengan stock 100
Hasil: ✅ 100 berhasil, 400 gagal (OUT_OF_STOCK)
Final: Stock = 0 (perfect accuracy!)
```

## ⚡ SETUP CEPAT (5 MENIT)

### **1. Start Database**
```bash
cd BE
docker-compose up -d
```

### **2. Install Dependencies**
```bash
go mod tidy
```

### **3. Run Application**
```bash
go run main.go
```

**Server akan start di `http://localhost:8080`**

### **4. Quick Test**
```bash
# Health check
curl http://localhost:8080/health

# Create order
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id":1,"quantity":1,"buyer_id":"test-user"}'

# Create settlement job
curl -X POST http://localhost:8080/jobs/settlement
```

## 🏗️ ARSITEKTUR SISTEM

### **Layered Architecture**
```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   HTTP     │    │   Service   │    │ Repository │
│  Handlers  │───▶│   Layer     │───▶│   Layer    │
└─────────────┘    └─────────────┘    └─────────────┘
                           │
                           ▼
                   ┌─────────────┐
                   │   Job       │
                   │  Manager    │
                   └─────────────┘
                           │
                           ▼
                   ┌─────────────┐
                   │   Workers   │
                   │ (4-16)     │
                   └─────────────┘
```

### **Komponen Utama**
- **Handlers**: HTTP endpoints untuk orders & jobs
- **Services**: Business logic (order creation, settlement processing)
- **Repository**: Data access layer dengan GORM
- **Job Manager**: Background job processing dengan channels
- **Workers**: Parallel processing untuk settlement jobs

## 🔄 CARA KERJA

### **1. Order Creation (Thread-Safe)**
```
Order Request → Stock Check → Stock Reservation → Order Creation
     ↓              ↓              ↓                ↓
  Validation    Database Lock   Transaction     Success Response
```

**Thread Safety Mechanisms:**
- ✅ **Database Level**: SELECT FOR UPDATE + transactions
- ✅ **Application Level**: Mutex protection
- ✅ **Concurrency Control**: Worker pool limits

### **2. Settlement Job Processing**
```
Job Creation → Batch Processing → Parallel Workers → CSV Export
     ↓              ↓                ↓              ↓
  Queue Job    Split 1M rows   4 workers/batch   Download file
```

**Performance Features:**
- **Batch size**: 10,000 rows per batch
- **Workers**: 4 workers per batch
- **Memory efficient**: No full-table loading
- **Progress tracking**: Real-time 0% → 100%

## 🌐 API ENDPOINTS

### **Orders**

#### `POST /orders` - Create Order
```json
// Request
{
  "product_id": 1,
  "quantity": 1,
  "buyer_id": "user-123"
}

// Response: 201 Created
{
  "order": {
    "id": 1,
    "product_id": 1,
    "buyer_id": "user-123",
    "quantity": 1,
    "status": "CONFIRMED",
    "created_at": "2024-01-01T00:00:00Z"
  }
}

// Error: 409 Conflict (OUT_OF_STOCK)
{
  "error": "OUT_OF_STOCK",
  "message": "Product stock is insufficient"
}
```

#### `GET /orders/:id` - Get Order Details
```json
// Response
{
  "order": {
    "id": 1,
    "product_id": 1,
    "buyer_id": "user-123",
    "quantity": 1,
    "status": "CONFIRMED",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### **Jobs**

#### `POST /jobs/settlement` - Create Settlement Job
```json
// Response
{
  "job_id": "job_1704067200000000000",
  "status": "QUEUED"
}
```

#### `GET /jobs/:id` - Get Job Status
```json
// Response
{
  "job_id": "job_1704067200000000000",
  "type": "SETTLEMENT",
  "status": "RUNNING",
  "progress": 45,
  "processed": 450000,
  "total": 1000000,
  "created_at": "2024-01-01T00:00:00Z"
}
```

#### `POST /jobs/:id/cancel` - Cancel Running Job
```json
// Response
{
  "message": "Job cancelled successfully",
  "job_id": "job_1704067200000000000"
}
```

## 🧪 TESTING & VALIDASI

### **Run All Tests**
```bash
# Dari root directory
go test ./tests/...

# Atau dari tests/ directory
cd tests/
go test -v
```

### **Key Test: Concurrent Ordering**
```bash
# Test yang membuktikan NO OVERSELLING
go test -v -run TestConcurrentOrdering
```

**Test ini membuktikan:**
- ✅ **500 concurrent orders** ke product dengan stock 100
- ✅ **Exactly 100 succeed**, 400 fail dengan OUT_OF_STOCK
- ✅ **Final stock: 0** - perfect accuracy maintained
- ✅ **Thread-safe implementation** dengan multiple locking strategies

### **Performance Test**
```bash
# Load testing script
./scripts/performance_test.sh

# Full system demo
./scripts/showcase.sh
```

### **Test Coverage**
```bash
go test -cover ./tests/...
```

## 📁 STRUKTUR PROJECT

```
BE/
├── main.go                    # Entry point aplikasi
├── go.mod                     # Dependencies
├── docker-compose.yml         # Database setup
├── config/
│   └── config.go              # Configuration management
├── internal/
│   ├── database/              # Database models & connection
│   │   ├── database.go        # DB connection
│   │   └── models.go          # GORM models
│   ├── handlers/              # HTTP endpoint handlers
│   │   ├── health_handler.go  # Health check
│   │   ├── order_handler.go   # Order endpoints
│   │   └── job_handler.go     # Job endpoints
│   ├── repository/            # Data access layer
│   │   ├── product_repository.go    # Product CRUD
│   │   ├── order_repository.go      # Order CRUD
│   │   ├── transaction_repository.go # Transaction CRUD
│   │   └── settlement_repository.go # Settlement CRUD
│   ├── services/              # Business logic layer
│   │   ├── order_service.go   # Order business logic
│   │   └── settlement_service.go    # Settlement processing
│   └── jobs/                  # Background job system
│       ├── job_manager.go     # Job queue management
│       └── worker.go          # Worker implementation
├── scripts/
│   ├── demo.sh                # Feature demonstration
│   ├── performance_test.sh    # Load testing
│   └── showcase.sh            # Complete system showcase
└── tests/                     # Test files directory
    ├── README.md             # Test documentation
    ├── order_test.go         # Order management tests
    ├── integration_test.go   # Integration tests
    └── system_test.go        # System tests
```

## 🔧 TROUBLESHOOTING

### **Common Issues & Solutions**

#### 1. **Database Connection Failed**
```bash
# Check if PostgreSQL is running
docker-compose ps

# View logs
docker-compose logs postgres

# Restart database
docker-compose restart postgres
```

#### 2. **Port Already in Use**
```bash
# Kill process using port 8080
lsof -ti:8080 | xargs kill -9

# Or change port in config
export PORT=8081
```

#### 3. **Permission Denied (Scripts)**
```bash
chmod +x scripts/*.sh
```

#### 4. **Go Dependencies Issues**
```bash
go mod tidy
go mod download
```

### **Environment Variables**
```bash
export WORKERS=8        # Number of workers (4-16)
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=password
export DB_NAME=indico_test
```

## ❓ FAQ

### **Q: Bagaimana sistem mencegah overselling?**
**A:** Multi-level protection:
1. **Database Level**: SELECT FOR UPDATE + transactions
2. **Application Level**: Mutex synchronization
3. **Concurrency Control**: Worker pool limits

### **Q: Berapa concurrent orders yang bisa dihandle?**
**A:** Sudah tested dengan **500+ concurrent orders** tanpa overselling.

### **Q: Bagaimana settlement job bekerja?**
**A:** 
1. Split 1M transactions jadi batches (10k rows)
2. Process parallel dengan 4 workers per batch
3. Real-time progress tracking
4. Export CSV file

### **Q: Apakah ada rate limiting?**
**A:** Belum ada, bisa ditambahkan untuk production.

### **Q: Bagaimana monitoring job progress?**
**A:** 
- GET `/jobs/:id` untuk status real-time
- Progress percentage (0-100%)
- Processed count vs total count

### **Q: Bisa cancel job yang sedang running?**
**A:** Ya, POST `/jobs/:id/cancel` untuk cancel running job.

## 🚀 NEXT STEPS

### **Immediate Improvements**
- [ ] Redis untuk job queue persistence
- [ ] Prometheus metrics integration
- [ ] API rate limiting
- [ ] Authentication & authorization

### **Advanced Features**
- [ ] WebSocket real-time updates
- [ ] Multiple export formats
- [ ] Webhook notifications
- [ ] Horizontal scaling support

## 🏆 KESIMPULAN

**Sistem ini berhasil membuktikan:**
1. ✅ **Thread-safe operations** - No overselling dengan 500+ concurrent orders
2. ✅ **High-performance processing** - Handle 1M+ transactions
3. ✅ **Clean architecture** - Repository pattern, proper separation
4. ✅ **Production-ready** - Comprehensive testing & error handling
5. ✅ **Scalable design** - Configurable workers, batch processing

**🎯 Mission Accomplished**: Sistem order management yang robust, scalable, dan thread-safe yang bisa handle high concurrency sambil maintain perfect data integrity.

## 📞 SUPPORT

**Jika ada pertanyaan atau masalah:**
1. Check troubleshooting section di atas
2. Run tests untuk validasi
3. Check logs untuk error details
4. Review code structure untuk understanding

**Happy Coding! 🚀**



