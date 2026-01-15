# Tasks: Add Minimal Server

## Tasks

1. **Initialize Gin server**

   - [x] Create a `main.go` file.
   - [x] Set up a basic Gin server with a health check endpoint.

2. **Configure PostgreSQL database**

   - Add a `config/` directory.
   - Create environment-specific directories under `config/` (e.g., `config/development/`, `config/production/`).
   - Create a `config/development/database.go` file for development environment database configuration.
   - Create a `config/production/database.go` file for production environment database configuration.
   - Use environment variables for database credentials.

3. **Update README.md**

   - Add dependencies: Gin, GORM, PostgreSQL.
   - Include setup instructions for running the server and configuring the database.

4. **Validate the setup**
   - Start the server and verify it runs without errors.
   - Test database connection with a sample query.
