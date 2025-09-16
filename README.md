# FileVault - Secure File Storage System

A production-grade file vault application with advanced features including deduplication, search, sharing, and admin management capabilities.

## 🚀 Features

### Core Features
- **File Deduplication**: SHA-256 content hashing to prevent duplicate storage
- **Drag & Drop Upload**: Multi-file uploads with progress tracking
- **Advanced Search**: Full-text search with filters (MIME type, size, date)
- **File Sharing**: Public/private sharing with access controls
- **User Management**: Role-based access control (User/Admin)
- **Storage Quotas**: Configurable per-user storage limits
- **Rate Limiting**: Configurable API rate limiting (2 RPS default)

### Security Features
- **JWT Authentication**: Secure token-based authentication
- **MIME Type Validation**: Content verification against declared types
- **Role-Based Access**: Admin and user privilege separation
- **File Access Control**: Users can only access their own files

### Admin Features
- **User Management**: View and manage user accounts
- **Quota Management**: Adjust user storage quotas
- **System Statistics**: Storage usage and deduplication metrics
- **File Analytics**: Download tracking and usage statistics

## 🛠 Tech Stack

### Backend
- **Go (Golang)**: RESTful API server
- **PostgreSQL**: Relational database with advanced indexing
- **JWT**: Authentication and authorization
- **Docker**: Containerized deployment

### Frontend
- **React 18**: Modern UI framework
- **TypeScript**: Type-safe development
- **Tailwind CSS**: Utility-first styling
- **React Router**: Client-side routing
- **Axios**: HTTP client with interceptors

## 📦 Installation & Setup

### Prerequisites
- Docker & Docker Compose
- Node.js 18+ (for development)
- Go 1.21+ (for backend development)

### Quick Start with Docker

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd file-vault-system
   ```

2. **Start the application**
   ```bash
   docker-compose up -d
   ```

3. **Access the application**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080

### Default Admin Account
- **Username**: admin
- **Password**: admin@123

## 🏗 Architecture

### Database Schema

#### Users Table
- User authentication and profile information
- Storage quota and usage tracking
- Role-based access control

#### Files Table
- File metadata and storage information
- Content hash for deduplication
- Upload tracking and statistics

#### File References Table
- User-to-file relationships for deduplication
- Folder organization support
- Reference counting for safe deletion

#### Shares Table
- File sharing permissions and tokens
- Public/private access control
- Expiration date management

### API Endpoints

#### Authentication
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/register` - User registration
- `GET /api/v1/users/profile` - Get user profile

#### File Management
- `POST /api/v1/files/upload` - Upload files
- `GET /api/v1/files` - List user files
- `GET /api/v1/files/:id` - Get file details
- `DELETE /api/v1/files/:id` - Delete file
- `GET /api/v1/search` - Search files

#### Admin Operations
- `GET /api/v1/admin/users` - List all users
- `PUT /api/v1/admin/users/:id/quota` - Update user quota
- `GET /api/v1/admin/stats` - System statistics

## 🔧 Configuration

### Environment Variables

#### Backend (Go)
- `DATABASE_URL`: PostgreSQL connection string
- `JWT_SECRET`: Secret key for JWT signing
- `UPLOAD_PATH`: File storage directory path
- `MAX_UPLOAD_SIZE`: Maximum file size (bytes)
- `RATE_LIMIT_RPS`: API rate limit (requests per second)

#### Frontend (React)
- `VITE_API_URL`: Backend API base URL

### File Storage
Files are stored with content-based directory structure:
```
uploads/
├── ab/
│   └── abc123...def (SHA-256 hash)
├── cd/
│   └── cde456...789
```

## 📊 Features in Detail

### File Deduplication
The system uses SHA-256 content hashing to identify duplicate files. When a duplicate is uploaded:
1. Content hash is calculated
2. Existing file is referenced instead of creating a new copy
3. Storage savings are tracked and reported
4. Reference counting ensures safe deletion

### Search & Filtering
Advanced search capabilities include:
- **Text Search**: Filename matching with LIKE queries
- **MIME Type**: Filter by file type (images, documents, etc.)
- **Size Range**: Filter by file size ranges
- **Date Range**: Filter by upload date
- **Combined Filters**: Multiple criteria can be applied simultaneously

### Storage Management
- **Quota Enforcement**: Prevents uploads exceeding user limits
- **Usage Tracking**: Real-time storage usage calculation
- **Deduplication Metrics**: Shows original vs. actual storage used
- **Admin Controls**: Quota adjustment and user management

## 🧪 Testing

### Manual Testing Checklist
- [ ] User registration and login
- [ ] File upload (single and multiple)
- [ ] File deduplication verification
- [ ] Search and filtering functionality
- [ ] File deletion and reference counting
- [ ] Admin user management
- [ ] Storage quota enforcement
- [ ] Rate limiting behavior

### API Testing
Use the provided Postman collection or test with curl:

```bash
# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin@123"}'

# Upload file
curl -X POST http://localhost:8080/api/v1/files/upload \
  -H "Authorization: Bearer <token>" \
  -F "files=@example.txt"
```

## 🚀 Production Deployment

### Security Considerations
1. **Change default credentials** immediately
2. **Use strong JWT secrets** in production
3. **Enable HTTPS** with proper SSL certificates
4. **Configure firewall rules** to restrict database access
5. **Set up backup procedures** for database and files

### Performance Optimization
1. **Database Indexing**: Indexes are pre-configured for optimal query performance
2. **File Storage**: Consider cloud storage (AWS S3, etc.) for scalability
3. **Caching**: Add Redis for session and query caching
4. **CDN**: Use CDN for static file delivery

### Monitoring
- **Health Checks**: API health endpoints for load balancers
- **Logging**: Structured logging for debugging and analytics
- **Metrics**: Track upload/download rates, storage usage, user activity

## 🤝 Development

### Backend Development
```bash
cd backend
go mod tidy
go run cmd/server/main.go
```

### Frontend Development
```bash
npm install
npm run dev
```

### Database Migrations
Migrations are automatically applied on container startup. For manual migration:
```bash
psql -U filevault -d filevault -f backend/supabase/migrations/001_init.sql
```

## 📝 Future Enhancements

### Planned Features
- [ ] **Real-time Notifications**: WebSocket-based upload progress and sharing notifications
- [ ] **File Previews**: Image, PDF, and document preview capabilities
- [ ] **Advanced Sharing**: Time-limited shares and password protection
- [ ] **Audit Logging**: Complete activity tracking and compliance features
- [ ] **API Versioning**: Versioned API endpoints for backward compatibility
- [ ] **Multi-tenant Support**: Organization-based file isolation

### Performance Improvements
- [ ] **Background Jobs**: Async processing for large uploads and operations
- [ ] **Caching Layer**: Redis-based caching for frequently accessed data
- [ ] **CDN Integration**: Direct upload to cloud storage providers
- [ ] **Horizontal Scaling**: Load balancer and multi-instance support

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙋‍♂️ Support

For questions, issues, or contributions:
1. Check the [Issues](../../issues) page for known problems
2. Create a new issue for bug reports or feature requests
3. Submit pull requests for contributions

---

Built with ❤️ for secure, efficient file storage and management.