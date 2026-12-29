# Instructions

## Before You Start

Make sure you've completed the environment setup.

**Local users:** the instructions below use the workspace psql connection string psql postgres postgres -h localhost. Substitute your local equivalent (e.g. psql -U postgres -d cms) wherever you see it. All SQL and meta-commands inside psql (\dt, \c, SELECT ...) are identical in both environments.

## Step 1: Define the Models

**Files:** models/page.go, models/post.go, and models/media.go

**Task:** Define data structures for Page and Post.

**Instructions:**

- Open each model file and define struct fields with appropriate GORM tags, as described in // TODO comments.
- Ensure fields like ID, Title, Content, Slug, CreatedAt, and UpdatedAt are included in each model.

## Step 2: Create Migrations for Models

**Files:** migrations/000002_create_media_table.up.sql, migrations/000002_create_media_table.down.sql, migrations/000003_create_posts_table.up.sql, migrations/000003_create_posts_table.down.sql

**Task:** Create migrations for Media and Post models.

**Instructions:**

**Complete the media table migration files:**

**migrations/000002_create_media_table.up.sql:**

- Define table with columns: id, url, type, created_at, updated_at
- Add appropriate data types and constraints
- Consider adding indexes for performance

**migrations/000002_create_media_table.down.sql:**

- Include cleanup logic to remove the table
- Drop any created indexes

**Complete the posts table migration files:**

**migrations/000003_create_posts_table.up.sql:**

- Define posts table with columns: id, title, content, author, created_at, updated_at
- Create post_media junction table for many-to-many relationship
- Add foreign key constraints with cascade delete

**migrations/000003_create_posts_table.down.sql:**

- Drop tables in correct order (post_media before posts)
- Ensure clean removal of all related objects

**Migration best practices:**

- Use appropriate data types (SERIAL for IDs, VARCHAR with limits, TEXT for content).
- Include NOT NULL constraints where needed.

Add timestamps with timezone support.

Consider adding indexes for frequently queried columns.

Ensure down migrations can cleanly reverse all changes.

**Example:** See migrations/000001_create_pages_table.up.sql and migrations/000001_create_pages_table.down.sql for a complete implementation.

## Step 3: Run Initial Database Migrations

**Task:** Apply the initial database schema to your PostgreSQL database.

### Option 1: Using GORM AutoMigrate (development environment)

If you're in the development environment (ENV=development), you can use GORM's AutoMigrate feature to automatically migrate your database schema based on your models.

Run the application to trigger AutoMigrate:

~~~bash
go run main.go
~~~

Verify the tables were created by connecting to your database with psql:

~~~bash
psql postgres postgres -h localhost
~~~

**Then inside psql:**

~~~text
\c cms
\dt
~~~

You should see pages, posts, media, and post_media in the table list. To inspect the schema of any one of them, use:

~~~text
\d posts
~~~

Exit psql with \q.

**Note:** Ensure that your main.go includes the AutoMigrate calls:

~~~go
if env == "development" {
    log.Println("Running AutoMigrate...")
    if err := db.AutoMigrate(&models.Page{}, &models.Post{}, &models.Media{}); err != nil {
        log.Fatalf("Failed to automigrate database: %v", err)
    }
}
~~~

### Option 2: Using golang-migrate (production environment)

For a more controlled migration process, especially in production environments (ENV=production), use golang-migrate to apply migrations from SQL files.

Install golang-migrate. In the Udacity workspace it is not pre-installed: see the install and export PATH commands on the Environment Setup page. (It is not saved between sessions, so reinstall it when you come back to a restarted workspace.)

Prepare migration files. Ensure your migration SQL files are correctly set up in the ./migrations directory. Example migration files:

~~~text
000001_create_pages_table.up.sql
000001_create_pages_table.down.sql
~~~

**Run migrations:**

~~~bash
migrate -database "postgres://postgres:postgres@localhost:5432/cms?sslmode=disable" -path ./migrations up
~~~

(Local users: substitute your own user/password/database in the connection string.)

**Verify the migrations using psql:**

~~~bash
psql postgres postgres -h localhost
~~~

~~~text
\c cms
\dt
\d posts
\q
~~~

**Note:** When running in production mode, ensure that your main.go does not perform AutoMigrate to prevent unintended schema changes.

## Step 4: Implement the GetPost Handler

**File:** controllers/post_controller.go

**Task:** Complete the GetPost function to retrieve a specific post by ID.

**Instructions:**

- Query the posts table to retrieve a specific post by ID.
- If there's an error, return a 500 status with an error message.
- If successful, return a 200 status and the post as JSON.

**Example:** See the GetPosts function in controllers/post_controller.go for a complete implementation.

## Step 5: Implement the CreatePost Handler

**File:** controllers/post_controller.go

**Task:** Complete the CreatePost function to create a new post.

**Instructions:**

- Bind JSON data from the request to the post struct.
- Validate required fields (Title and Content).
- Insert the new post into the database.
- Return a 201 status and the created post as JSON.

## Step 6: Implement UpdatePost and DeletePost Handlers

**File:** controllers/post_controller.go

**Task:** Implement UpdatePost and DeletePost functions.

**Instructions:**

**UpdatePost:**

- Bind the update data to the post struct.
- Find the post by ID and update its fields.

**DeletePost:**

- Find the post by ID and delete it from the database.
- If not found, return a 404 status.

## Step 7: Implement the Page Controller

Repeat the CRUD implementation as outlined above for page_controller.go.

## Step 8: Implement the Media Controller

Repeat the CRUD implementation as outlined above for media_controller.go.

## Step 9: Implement the Routes

**File:** routes/routes.go

**Task:** Define the routes for the API using Gin and link them to the handlers.

**Instructions:**

**Add database middleware that:**

- Stores the db instance in the context using a db key.
- Calls Next() to continue to the next handler.

**Create an API version group that:**

- Uses router.Group() to create a new route group.
- Sets the group prefix to /api/v1.
- Stores the group in a variable for adding routes.

Within the api group, use router.GET(), router.POST(), router.PUT(), and router.DELETE() methods to define routes for pages, posts, and media.

Mount the routes under the /api/v1 prefix.

## Step 10: Run the Application and Test Endpoints

**Task:** Start the server and test the API endpoints manually.

**Instructions:**

**Run the application:**

~~~bash
go run main.go
~~~

Test endpoints using cURL.

The API runs on http://localhost:8080, in the workspace and locally (in the workspace, the IDE itself uses port 3000).

**Get all posts:**

~~~bash
curl -X GET http://localhost:8080/api/v1/posts
~~~

**Create a new post:**

~~~bash
curl -X POST http://localhost:8080/api/v1/posts \
     -H "Content-Type: application/json" \
     -d '{"title": "First Post", "content": "This is the content of the first post.", "author": "Admin"}'
~~~

Verify responses. Ensure that the API responds with the correct status codes and data.

Verify the data was saved by opening psql and querying the table directly:

~~~bash
psql postgres postgres -h localhost
~~~

~~~text
\c cms
SELECT id, title, author, created_at FROM posts;
\q
~~~

## Step 11: Write Unit Tests for Page Controller

Unit tests verify the functionality of individual components, such as controllers and services, in isolation. The tests use mocks to simulate database interactions and focus on request/response handling and error handling.

**Our unit tests focus on:**

- Controllers (Media, Post, Page)
- Request/response handling
- Database interactions (using mocks)
- Error handling

**Files:** controllers/page_controller_test.go

**Task:** Write unit tests for each CRUD operation in page_controller.go.

**Instructions:**

- Use httptest to simulate HTTP requests and testify for assertions.
- Mock database calls to ensure tests are isolated from real data.

**Example:** See the TestGetPages function in controllers/page_controller_test.go for a complete implementation.

## Step 12: Write Unit Tests for Post Controller

**Files:** controllers/post_controller_test.go

**Task:** Write unit tests for each CRUD operation in post_controller.go.

**Instructions:**

- Use httptest to simulate HTTP requests and testify for assertions.
- Mock database calls to ensure tests are isolated from real data.

## Step 13: Write Unit Tests for Media Controller

**Files:** controllers/media_controller_test.go

**Task:** Write unit tests for each CRUD operation in media_controller.go.

**Instructions:**

- Use httptest to simulate HTTP requests and testify for assertions.
- Mock database calls to ensure tests are isolated from real data.

## Step 14: Run Unit Tests

~~~bash
# Run all unit tests with verbose output
go test ./controllers -v

# Run specific controller tests
go test ./controllers -run TestGetMedia -v
go test ./controllers -run TestCreatePost -v
go test ./controllers -run TestUpdatePage -v

# Run tests with coverage
go test ./controllers -cover
~~~

**Instructions:**

- This command runs all unit tests in the controllers package.
- Ensure your unit tests cover all CRUD operations and handle both success and error cases.
- Use go test -cover to check test coverage.

## Step 15: Write Integration Tests

Integration tests verify the functionality of the API as a whole, including interactions between components and the database.

**Files:** tests/integrations/main_test.go, post_test.go, media_test.go

**Task:** Write integration tests to validate the end-to-end functionality of each API endpoint.

**Instructions:**

- Implement the setup() and cleanup() functions to prepare the test environment and clean up after tests in main_test.go.
- Implement the "Get All Media" test case in media_test.go.
- Implement the "Create Post with Media" test case in post_test.go.
- Implement the "Get Posts with Filter" test case in post_test.go.

**Guidelines:**

- Integration tests should use a test database to validate that CRUD operations affect data as expected.
- Each test should cover full CRUD operations to ensure the endpoints interact with the database correctly.

## Step 16: Run Integration Tests

**Prerequisites:**

- A test database called cms_test (you created this back in the Environment Setup step).
- The integration suite reads `.env.test` via `setup()` in `tests/integrations/main_test.go`. The workspace starter includes defaults. If your local file is empty, use the example below and adjust the credentials (see Optional — Local Environment Setup).

> **Warning** — Recreating `cms_test` deletes all data in that database.

Recreate the test database from the CLI if you want a clean slate before running tests. From your shell:

~~~bash
psql postgres postgres -h localhost -c "DROP DATABASE IF EXISTS cms_test;"
psql postgres postgres -h localhost -c "CREATE DATABASE cms_test;"
~~~

You can verify the test database exists by opening psql interactively:

~~~bash
psql postgres postgres -h localhost
~~~

~~~text
\l
\q
~~~

**Workspace defaults for `.env.test`:**

~~~text
# .env.test (already in the starter)
TEST_DB_HOST=127.0.0.1
TEST_DB_USER=postgres
TEST_DB_PASSWORD=postgres
TEST_DB_NAME=cms_test
TEST_DB_PORT=5432
~~~

**Commands:**

~~~bash
# Run all tests (unit, then integration)
go test ./... -v -short
go test ./tests/integrations/... -v

# Run only integration tests
go test ./tests/integrations/... -v

# Run specific integration tests
go test ./tests/integrations -run TestMediaIntegration -v
go test ./tests/integrations -run TestPostIntegration -v
~~~

**Instructions:**

These commands run integration tests, which test your application end-to-end.

Ensure that the test database is clean before running tests to avoid data contamination. You can confirm this by connecting with psql:

~~~bash
psql postgres postgres -h localhost
~~~

~~~text
\c cms_test
\dt
\q
~~~

Use the two psql ... -c commands above to recreate the test database if needed.
