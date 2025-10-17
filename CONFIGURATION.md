# Configuration Guide

This application uses a robust configuration system based on Viper that supports multiple configuration sources with proper precedence.

## Configuration Sources (in order of precedence)

1. **Environment Variables** (highest priority)
2. **`.env` File** (loaded automatically)
3. **Configuration Files** (YAML, JSON, TOML)
4. **Default Values** (lowest priority)

## Environment Variables

### Using .env File (Recommended for Development)

Create a `.env` file in the project root with your environment variables:

```bash
# Copy the template
cp env_template.txt .env

# Edit the .env file with your values
```

### Using System Environment Variables

All configuration can be set via environment variables with the `AUTH_SERVICE` prefix:

```bash
# Database Configuration
export AUTH_SERVICE_DATABASE_HOST=localhost
export AUTH_SERVICE_DATABASE_PORT=3306
export AUTH_SERVICE_DATABASE_USER=myuser
export AUTH_SERVICE_DATABASE_PASSWORD=mypassword
export AUTH_SERVICE_DATABASE_NAME=auth_db

# Server Configuration
export AUTH_SERVICE_SERVER_PORT=8080
export AUTH_SERVICE_SERVER_HOST=0.0.0.0

# JWT Configuration
export AUTH_SERVICE_JWT_SECRET_KEY=your-super-secret-key
export AUTH_SERVICE_JWT_DURATION=24

# Logging Configuration
export AUTH_SERVICE_LOG_LEVEL=info
export AUTH_SERVICE_LOG_FORMAT=json
export AUTH_SERVICE_LOG_OUTPUT_PATH=logs/auth-service.log

# Environment
export AUTH_SERVICE_ENVIRONMENT=production
```

## Configuration Files

The application looks for configuration files in the following locations:

1. Current directory (`.`)
2. `./config/` directory
3. `/etc/auth-service/` (system-wide)
4. `$HOME/.auth-service/` (user-specific)

### Supported Formats

- **YAML** (recommended): `config.yaml`
- **JSON**: `config.json`
- **TOML**: `config.toml`

### Example Configuration File (`config.yaml`)

```yaml
environment: development

database:
  host: "127.0.0.1"
  port: 3306
  user: "auth_user"
  password: "your_secure_password"
  name: "auth_db"
  ssl_mode: "disable"

server:
  port: "8080"
  host: "0.0.0.0"
  read_timeout: 30
  write_timeout: 30
  idle_timeout: 60

jwt:
  secret_key: "your-super-secret-jwt-key-change-this-in-production"
  duration: 24  # hours

log:
  level: "info"
  format: "json"
  output_path: "logs/auth-service.log"
```

## Configuration Structure

### Database Configuration
- `host`: Database host address
- `port`: Database port (1-65535)
- `user`: Database username
- `password`: Database password
- `name`: Database name
- `ssl_mode`: SSL mode for connection

### Server Configuration
- `port`: Server port (1-65535)
- `host`: Server host address
- `read_timeout`: Read timeout in seconds
- `write_timeout`: Write timeout in seconds
- `idle_timeout`: Idle timeout in seconds

### JWT Configuration
- `secret_key`: Secret key for JWT signing (required)
- `duration`: Token duration in hours

### Log Configuration
- `level`: Log level (debug, info, warn, error)
- `format`: Log format (json, text)
- `output_path`: Log file path

## Validation

The configuration system includes built-in validation:

- Required fields are checked
- Port numbers are validated (1-65535)
- JWT secret key is required
- Duration values must be positive

## Usage in Code

```go
// Load configuration
cfg, err := config.GetConfig()
if err != nil {
    log.Fatal("Failed to load configuration", err)
}

// Access configuration values
dbHost := cfg.Database.Host
serverPort := cfg.Server.Port
jwtSecret := cfg.JWT.SecretKey

// Get formatted values
dsn := cfg.GetDSN()                    // Database connection string
serverAddr := cfg.GetServerAddress()    // Server address for binding

// Environment checks
if cfg.IsDevelopment() {
    // Development-specific logic
}
if cfg.IsProduction() {
    // Production-specific logic
}
```

## Best Practices

1. **Never commit secrets**: Use `.env` files for development and environment variables for production
2. **Use different configs per environment**: Development, staging, production
3. **Validate configuration**: The system validates all required fields
4. **Use environment variables in production**: More secure and flexible
5. **Keep config files in version control**: For non-sensitive defaults
6. **Use `.env` for development**: Easy to manage and share with team
7. **Keep `.env` out of version control**: Add to `.gitignore`

## Security Considerations

- JWT secret keys should be strong and unique per environment
- Database passwords should be managed securely
- Use environment variables for production secrets
- Consider using secret management services for production 