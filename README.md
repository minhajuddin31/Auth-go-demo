# Authentication microservice
This project is an authentication microservice written in go that follows Clean Architecture and SOLID patterns.

## Installation
```bash
$ go mod download
```

## Database Setup
This service uses MySQL as its database. Follow these steps to set up the database:

1. Install MySQL if you haven't already
2. Connect to MySQL as root:
```bash
mysql -u root -p
```

3. Create the database and user:
```sql
CREATE DATABASE myapp;

-- Check current password policy
SHOW VARIABLES LIKE 'validate_password%';

-- If needed, adjust password policy (optional)
SET GLOBAL validate_password.policy = LOW;
SET GLOBAL validate_password.length = 8;

-- Create user with a strong password
CREATE USER 'myuser'@'localhost' IDENTIFIED BY 'P@ssw0rd123!';
GRANT ALL PRIVILEGES ON myapp.* TO 'myuser'@'localhost';
FLUSH PRIVILEGES;
```

4. Verify the user and permissions:
```sql
SELECT user, host FROM mysql.user WHERE user = 'myuser';
SHOW GRANTS FOR 'myuser'@'localhost';
```

5. If you're still having connection issues, try creating the user with a different host:
```sql
CREATE USER 'myuser'@'%' IDENTIFIED BY 'P@ssw0rd123!';
GRANT ALL PRIVILEGES ON myapp.* TO 'myuser'@'%';
FLUSH PRIVILEGES;
```

6. Set up the following environment variables (or use the defaults):
```bash
# Database Configuration
export DB_HOST=127.0.0.1
export DB_PORT=3306
export DB_USER=myuser
export DB_PASSWORD=P@ssw0rd123!
export DB_NAME=myapp

# Application Configuration
export APP_PORT=3000
export APP_SECRET_KEY=your_secret_key_here
```

### Troubleshooting Database Connection

If you encounter "Access denied" errors:

1. Verify MySQL is running:
```bash
sudo systemctl status mysql
```

2. Check if you can connect with the credentials:
```bash
mysql -u myuser -p
```

3. If the above fails, try these steps:
   - Drop and recreate the user:
   ```sql
   DROP USER IF EXISTS 'myuser'@'localhost';
   DROP USER IF EXISTS 'myuser'@'%';
   CREATE USER 'myuser'@'%' IDENTIFIED BY 'P@ssw0rd123!';
   GRANT ALL PRIVILEGES ON myapp.* TO 'myuser'@'%';
   FLUSH PRIVILEGES;
   ```
   - Make sure the password matches exactly
   - Try using 127.0.0.1 instead of localhost in the connection string
   - Check MySQL error logs for more details

### MySQL Password Policy
MySQL has a password validation policy that requires passwords to meet certain criteria:
- At least 8 characters long
- Contains at least one uppercase letter
- Contains at least one lowercase letter
- Contains at least one number
- Contains at least one special character

If you need to use a different password, make sure it meets these requirements or adjust the policy using:
```sql
SET GLOBAL validate_password.policy = LOW;
SET GLOBAL validate_password.length = 8;
```

## Logging
The service uses structured logging with file rotation. Logs are written to both console and file:

- Log files are stored in the `logs` directory
- Each log file is limited to 100MB
- Up to 3 backup files are kept
- Log files older than 28 days are automatically deleted
- Rotated log files are compressed to save space
- Logs are in JSON format for easy parsing

Log files:
- `logs/auth-service.log` - Current log file
- `logs/auth-service.log.1` - First backup
- `logs/auth-service.log.2` - Second backup
- `logs/auth-service.log.3` - Third backup

## Routes
This microservice has an Authentication Controller in charge of handling authentication requests using gin.

| Route | Method | Input | Output |
| ----- | ------ | ----- | ------ |
| /auth/register | POST | [Register](https://github.com/marcoshuck/auth-go/blob/master/pkg/dto/register.go) | [Public User](https://github.com/marcoshuck/auth-go/blob/master/pkg/dto/user.go#L22) |
| /auth/login | POST | [Login](https://github.com/marcoshuck/auth-go/blob/master/pkg/dto/login.go) | [Access Token](https://github.com/marcoshuck/auth-go/blob/master/pkg/controller/auth_controller.go#L41) |

## Usage

```go
func main() {
	// Initialize router
	router := http.NewRouter()

	// Initialize db connection
	db, err := gorm.Open("mysql", cfg.GetDSN())
	if err != nil {
		panic(err)
	}

	// Set connection pool settings
	db.DB().SetMaxIdleConns(10)
	db.DB().SetMaxOpenConns(100)
	db.LogMode(true)

	// Migrate models
	model.Migrate(db)

	// Initialize validator
	v := validator.NewValidator()

	// Initialize user layers
	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository, v)

	// Initialize auth layers
	authService := service.NewAuthService(userService, v, []byte(cfg.AppSecret))
	authController := controller.NewAuthController(authService)

	// Register routes
	router = http.Register(router, authController)

	// Run http server
	err = router.Run(":" + cfg.AppPort)
	if err != nil {
		panic(err)
	}
}
```

## Contributing
Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

Please make sure to update tests as appropriate.

## TODO
- [ ] Refresh tokens
    - [ ] Invalidation
- [X] Logging
- [X] Validation
- [ ] CI/CD
- [ ] Error handling
- [ ] Event subscription/publishing
- [ ] API Rest layers tests (Controller, service, repository)
- [ ] Integration tests.