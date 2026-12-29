# Rubric

Use this project rubric to understand and assess the project criteria.

## Section 1: Model Definition and Database Schema

### Models, fields, and relationships

- [ ] Define Page, Post, and Media in separate files.
- [ ] Include appropriate fields with GORM tags in each model.
- [ ] Establish a many-to-many relationship between Post and Media.
- [ ] Mark required fields with validation tags.

### Database migrations

- [ ] Create SQL migration files for each model in `migrations/`.
- [ ] Include both up and down migrations.
- [ ] Define appropriate data types, constraints, and relationships.
- [ ] Implement foreign key constraints and junction tables correctly.

### Database connection

- [ ] Read connection settings from environment variables.
- [ ] Support development and production environments.
- [ ] Handle database connection errors.

## Section 2: Controller Implementation

### Page CRUD operations

- [ ] Implement `GetPages`, `GetPage`, `CreatePage`, `UpdatePage`, and `DeletePage`.
- [ ] Validate input, perform database operations, and format responses in each handler.
- [ ] Handle errors for each operation.

### Post CRUD operations and media relationships

- [ ] Implement `GetPosts`, `GetPost`, `CreatePost`, `UpdatePost`, and `DeletePost`.
- [ ] Manage associated Media items correctly in Post handlers.
- [ ] Implement filtering in `GetPosts`.
- [ ] Handle errors for each operation.

### Media CRUD operations

- [ ] Implement `GetMedia`, `GetMediaByID`, `CreateMedia`, and `DeleteMedia`.
- [ ] Validate input, perform database operations, and format responses in each handler.
- [ ] Handle errors for each operation.

## Section 3: API Routing

- [ ] Configure routes for all CRUD operations for Page, Post, and Media.
- [ ] Follow RESTful API conventions.
- [ ] Group routes under `/api/v1`.
- [ ] Inject the database instance into the request context.

## Section 4: Testing

### Controller unit tests

- [ ] Test all controller functions for Pages, Posts, and Media.
- [ ] Use mocks to isolate controllers from database dependencies.
- [ ] Verify success and error cases.
- [ ] Cover the main execution paths.

### End-to-end integration tests

- [ ] Implement test setup and teardown.
- [ ] Cover key API flows, including creating a post with media and filtering posts.
- [ ] Use a separate test database.
- [ ] Verify that database operations have the expected effects.

## Section 5: Application Setup and Execution

### Main application

- [ ] Configure the database connection in `main.go`.
- [ ] Configure the application based on the environment.
- [ ] Run `AutoMigrate` only in development.
- [ ] Implement proper error handling and logging.

### Code organization and documentation

- [ ] Organize code into appropriate packages and files.
- [ ] Explain the purpose of functions and types in clear comments.
- [ ] Format code consistently.
- [ ] Explain how to set up and run the application in the README or other documentation.

## Suggestions to Make Your Project Stand Out

These enhancements are optional.

### Enhanced API Features

- Implement pagination for list endpoints.
- Add sorting options for list endpoints.
- Implement search beyond basic filtering.

### Authentication and Authorization

- Add JWT-based authentication.
- Implement role-based access control for different API endpoints.

### Advanced Database Features

- Implement soft deletion.
- Track changes to pages and posts with content versioning.
- Support more complex queries.

### Documentation

- Add Swagger/OpenAPI documentation for the API.
- Generate API documentation using Go's documentation tools.

### Performance Optimization

- Implement caching.
- Add database indexes beyond the basics.
- Implement request throttling or rate limiting.
