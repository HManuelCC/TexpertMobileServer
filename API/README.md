# API Documentation

## Overview
This project is a simple HTTP server implemented in Go, designed to handle user authentication through token-based mechanisms. It includes endpoints for user registration and login, as well as middleware for token validation and renewal.

## Project Structure
```
API
├── cmd
│   └── server
│       └── main.go          # Entry point of the application
├── internal
│   ├── http
│   │   ├── router.go        # Defines application routes
│   │   ├── handlers
│   │   │   └── auth.go      # Handler functions for auth endpoints
│   │   └── middleware
│   │       └── auth.go      # Middleware for token validation
│   ├── auth
│   │   └── token.go         # Token creation and management
│   └── types
│       └── models.go        # Data models for the application
├── go.mod                    # Module definition and dependencies
└── README.md                 # Project documentation
```

## Setup Instructions
1. Clone the repository to your local machine.
2. Navigate to the project directory.
3. Run `go mod tidy` to install the necessary dependencies.
4. Start the server by executing `go run cmd/server/main.go`.

## Usage
- **Registration Endpoint**: `/register`
- **Login Endpoint**: `/login`
- **Token Renewal**: Middleware will automatically handle token renewal for authenticated requests.

## Contributing
Feel free to submit issues or pull requests for improvements and bug fixes.