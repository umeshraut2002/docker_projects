
---

# Phase 1 — Create Project

```bash
mkdir go-url-shortener

cd go-url-shortener

go mod init github.com/umeshraut/go-url-shortener
```

Don't run the application yet.

---

# Phase 2 — Write Your First Dockerfile

Your task is to write a Dockerfile that:

* Uses the official Go image
* Sets a working directory
* Copies project files
* Downloads Go modules
* Builds the application
* Exposes port `8080`
* Starts the application

**Don't copy from Google.** Write it yourself.

---

# Phase 3 — Build the Image

```bash
docker build -t go-url-shortener:v1 .
```

If it fails:

* Read the error.
* Fix the Dockerfile.
* Build again.

This debugging process is where you'll learn the most.

---

# Phase 4 — Run the Container

```bash
docker run -p 8080:8080 go-url-shortener:v1
```

Visit:

```
http://localhost:8080
```

If you see your API response, you've successfully containerized your first Go app.

---

# Phase 5 — Add Features

Each time you add a feature:

1. Change the Go code.
2. Build a new image.
3. Run the container again.
4. Test the API.

Example:

```text
Add /health endpoint

↓

docker build

↓

docker run

↓

Test in browser or Postman

↓

Repeat
```

---

# Phase 6 — Add PostgreSQL

At this point, **don't install PostgreSQL on your computer**.

Instead, use Docker.

Create a `docker-compose.yml` with two services:

* `app` (your Go application)
* `db` (PostgreSQL)

Your goals are to:

* Connect the app to the database.
* Use environment variables.
* Store database data in a named volume.
* Place both services on the same Docker network.

---

# Phase 7 — Develop with Compose

Now your workflow becomes:

```bash
docker compose up --build
```

Test your APIs.

Modify the code.

Run:

```bash
docker compose up --build
```

again.

---

# Phase 8 — Improve Developer Experience

Instead of rebuilding after every code change, use:

* A bind mount to sync your source code into the container.
* A Go live-reload tool such as `air` (optional, after you understand the basics).

This lets you save a file and immediately see changes without rebuilding the image each time.

---

# Phase 9 — Multi-stage Dockerfile

Once the project is complete, replace your development Dockerfile with a production-oriented multi-stage Dockerfile.

Goals:

* Builder stage compiles the Go binary.
* Runtime stage contains only the binary.
* Compare image sizes:

  * Standard Go image
  * Alpine runtime
  * Distroless or `scratch`

---

# Phase 10 — Production Enhancements

Finally, improve your container by adding:

* Health checks
* Non-root user
* `.dockerignore`
* Restart policy (via Compose)
* Resource limits
* Environment variable management
* Image version tags

---

# Your Daily Docker Workflow

```text
Write Go Code
        │
        ▼
docker build
        │
        ▼
docker run / docker compose up
        │
        ▼
Test API
        │
        ▼
Fix Bugs
        │
        ▼
Repeat
```


### Suggested learning order

| Stage | Focus                   |
| ----- | ----------------------- |
| 1     | Basic Dockerfile        |
| 2     | `.dockerignore`         |
| 3     | `docker build`          |
| 4     | `docker run`            |
| 5     | Docker volumes          |
| 6     | Docker Compose          |
| 7     | Custom networks         |
| 8     | Multi-stage Dockerfile  |
| 9     | Health checks           |
| 10    | Production optimization |
