# Hareta E-Commerce Platform Code Structure

This document provides a detailed overview of the code structure in the Hareta E-Commerce Platform, helping developers understand how the application is organized and where to find specific functionality.

## Directory Structure

```
hareta-backend/
├── appCommon/              # Common utilities and shared components
├── cmd/                    # Application entry points and command handlers
│   └── handlers/           # HTTP routing and API endpoint handlers
├── components/             # Reusable component implementations
├── middleware/             # HTTP middleware functions
├── modules/                # Core business domain modules
├── plugin/                 # External service integrations
│   ├── locker/             # Distributed locking mechanisms
│   ├── pubsub/             # Publish-subscribe patterns
│   └── rabbitmq/           # RabbitMQ integration
├── subscriber/             # Message queue subscribers
├── main.go                 # Application entry point
└── docker-compose.yaml     # Container configuration
```

## Core Module Structure

Each domain module follows a consistent structure:

```
modules/<module_name>/
├── model/                  # Data structures and domain entities
├── biz/                    # Business logic implementation
├── storage/                # Data persistence operations
└── transport/              # HTTP request handlers
    └── gin/                # Gin framework implementations
```

## Key Files and Their Purposes

### Application Entry

- **main.go**: Application entry point, configures timezone and starts the application
- **cmd/root.go**: Initializes services, middleware, and starts the HTTP server
- **cmd/handlers/handlers.go**: Configures all API routes and connects them to handlers

### Configuration and Common Utilities

- **appCommon/const.go**: System-wide constants and configuration values
- **appCommon/sql_model.go**: Base model for database entities
- **appCommon/app_error.go**: Standardized error handling
- **appCommon/paging.go**: Pagination utilities for list endpoints

### Middleware

- **middleware/allow_cors.go**: CORS configuration for cross-origin requests
- **middleware/authorization.go**: Authentication checks for protected endpoints
- **middleware/admin_auth.go**: Admin-specific authorization checks
- **middleware/rate_limit.go**: Request rate limiting for API protection
- **middleware/recover.go**: Error recovery to prevent server crashes

## Domain Modules Overview

### User Module

Handles user authentication, registration and profile management.

- **models/user/model/user.go**: User entity definition
- **models/user/storage/*.go**: User data persistence operations
- **models/user/biz/login.go**, **register.go**: Authentication business logic
- **models/user/transport/gin/*.go**: User-related HTTP handlers

### Item Module

Manages product catalog, inventory, and product information.

- **models/item/model/item.go**: Product entity definition
- **models/item/storage/*.go**: Product CRUD operations
- **models/item/biz/**: Product business logic
- **models/item/transport/gin/*.go**: Product API endpoints

### Cart Module

Shopping cart functionality for users.

- **models/cart/model/cart.go**: Cart entity definition
- **models/cart/storage/*.go**: Cart CRUD operations
- **models/cart/biz/**: Cart business logic
- **models/cart/transport/gin/*.go**: Cart API endpoints

### Order Module

Order creation, processing, and management.

- **models/order/model/order.go**: Order entity definition
- **models/order/storage/*.go**: Order CRUD operations
- **models/order/biz/**: Order business logic
- **models/order/transport/gin/*.go**: Order API endpoints

### Blog Module

Content management for articles and posts.

- **models/blog/model/blog.go**: Blog entity definition
- **models/blog/storage/*.go**: Blog CRUD operations
- **models/blog/biz/**: Blog business logic
- **models/blog/transport/gin/*.go**: Blog API endpoints

## HTTP Routes and API Endpoints

The main API routes are defined in `cmd/handlers/handlers.go` and include:

```
POST   /register                   # User registration
POST   /login                      # User login
POST   /send-verification-code     # Email verification
GET    /check-verification-code/:id # Verify email link
GET    /item/:id                   # Get product details
GET    /item                       # List products
GET    /item/filter                # Filter products by type
POST   /auth/cart                  # Add item to cart
GET    /auth/cart                  # List cart items
POST   /auth/order                 # Create order
GET    /auth/order                 # List user orders
GET    /blog                       # List blog posts
GET    /blog/:id                   # Get blog post details
```

Admin-specific routes are protected with the admin authorization middleware:

```
POST   /auth/item                  # Create product (admin only)
PUT    /auth/item                  # Update product (admin only)
DELETE /auth/item                  # Delete product (admin only)
POST   /blog                       # Create blog post (admin only)
PUT    /blog                       # Update blog post (admin only)
DELETE /blog                       # Delete blog post (admin only)
```

## Database Structure

The application uses GORM to interact with a relational database. Key tables include:

- **user**: User accounts and authentication
- **item**: Products with attributes and inventory
- **cart**: Shopping cart items
- **order**: Customer orders 
- **item_order**: Order line items
- **event**: Promotional events
- **blog**: Content articles
- **image**: Image storage metadata

Examples of common database queries can be found in the [SQL Queries document](sql-queries.md).

## External Service Integrations

- **plugin/rabbitmq/**: RabbitMQ integration for asynchronous messaging
- **cmd/root.go**: Redis configuration for caching
- **cmd/root.go**: AWS S3 configuration for file storage
- **cmd/root.go**: Email service configuration for notifications

## Authentication and Security

- **middleware/authorization.go**: JWT token validation
- **appCommon/salt.go**: Password hashing and salting
- **middleware/admin_auth.go**: Role-based access control

## Error Handling

- **appCommon/app_error.go**: Custom error types
- **middleware/recover.go**: Global error handling middleware
- Each module defines its own domain-specific errors

## Deployment and Infrastructure

- **Dockerfile**: Container configuration
- **docker-compose.yaml**: Multi-container setup
- **Jenkinsfile**: CI/CD pipeline configuration

---

This code structure document should help developers navigate the Hareta codebase and understand how different components interact. For more details about the architecture, refer to the [Architecture Design document](architecture-design.md). 