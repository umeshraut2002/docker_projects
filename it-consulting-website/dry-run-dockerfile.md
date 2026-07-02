
Let's do a **dry run** of this Dockerfile as if Docker itself is executing every instruction.

```dockerfile
FROM nginx:alpine

RUN rm -rf /usr/share/nginx/html/*

COPY . /usr/share/nginx/html/

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
```

---

# Step 1

```dockerfile
FROM nginx:alpine
```

## What Docker does

Suppose you execute

```bash
docker build -t mywebsite .
```

Docker first looks for

```
Dockerfile
```

Then it reads the first instruction.

```
FROM nginx:alpine
```

Docker now asks

> "Do I already have nginx:alpine image locally?"

Check:

```
docker images
```

If not found...

Docker contacts Docker Hub.

```
Docker Hub
      │
      ▼
Downloading nginx:alpine...
```

It downloads multiple image layers.

Example

```
Layer 1
Layer 2
Layer 3
Layer 4
```

Those layers contain

```
Linux (Alpine)
+
BusyBox
+
Nginx binaries
+
Default nginx configuration
+
Default HTML page
```

After downloading

Docker creates a temporary filesystem.

Imagine

```
Container Filesystem

/

├── bin
├── etc
│     └── nginx
├── usr
│     └── share
│            └── nginx
│                    └── html
│                          ├── index.html
│                          └── 50x.html
```

Nothing has run yet.

Docker simply says

> "This will be my base image."

---

# Step 2

```dockerfile
RUN rm -rf /usr/share/nginx/html/*
```

Now Docker starts a **temporary container** from the base image.

Imagine

```
nginx:alpine Image

        │
        ▼

Temporary Container
```

Inside that temporary container it executes

```
rm -rf /usr/share/nginx/html/*
```

Linux interprets

```
rm
```

means

Remove files.

```
-r
```

Recursive.

```
-f
```

Force delete.

Path

```
/usr/share/nginx/html/*
```

means

Delete everything inside

```
html/
```

Before

```
html

├── index.html
└── 50x.html
```

After

```
html

(empty)
```

Now Docker stops the temporary container.

Instead of throwing it away...

Docker saves this filesystem as a **new image layer**.

Think like this

```
Layer 1
Base OS

↓

Layer 2
Installed nginx

↓

Layer 3
Deleted default website
```

Every RUN creates another image layer.

---

# Step 3

```dockerfile
COPY . /usr/share/nginx/html/
```

Docker now looks at your project folder.

Suppose

```
website/

Dockerfile

index.html

style.css

script.js

images/

logo.png
```

The dot

```
.
```

means

```
Current directory
```

Docker copies everything.

Before

```
Your PC

index.html

style.css

script.js
```

After

```
Image Filesystem

/usr/share/nginx/html/

index.html

style.css

script.js

images/logo.png
```

Now another layer is created.

```
Layer 1

↓

Layer 2

↓

Layer 3

↓

Layer 4
Copied website files
```

Nothing is running yet.

Docker is only building the image.

---

# Step 4

```dockerfile
EXPOSE 80
```

Many beginners think this opens the port.

It does **not**.

It only writes metadata into the image.

Docker stores

```
This application intends to use

Port 80
```

Imagine image metadata

```
Image

Port

80
```

No firewall changes.

No port opening.

No networking.

Only metadata.

---

# Step 5

```dockerfile
CMD ["nginx", "-g", "daemon off;"]
```

Again...

Nothing runs during build.

Docker simply stores

```
Default command

nginx -g "daemon off;"
```

Think

```
Image

Default startup command

↓

nginx

-g

daemon off;
```

Still no container.

The build finishes.

---

# Final Image

Now Docker has produced

```
company:v1
```

Inside

```
company:v1

│

├── Alpine Linux

├── Nginx

├── Your Website

├── Port 80 Metadata

└── Startup Command
```

---

# What happens when you run

```bash
docker run -p 8080:80 company:v1
```

Now Docker creates a **real container**.

```
Image

↓

Container
```

Container filesystem

```
/

├── nginx

├── html

│      ├── index.html

│      ├── style.css

│      └── script.js
```

Docker executes

```
CMD
```

which becomes

```bash
nginx -g "daemon off;"
```

---

# What does nginx do?

Nginx starts.

Reads configuration

```
/etc/nginx/nginx.conf
```

Finds

```
root

/usr/share/nginx/html
```

Starts listening

```
Port 80
```

Container

```
80
```

Host

```
8080
```

because of

```bash
-p 8080:80
```

Mapping

```
Your Browser

↓

localhost:8080

↓

Docker

↓

Container Port 80

↓

Nginx

↓

index.html
```

---

# Why `daemon off;`?

Normally, Nginx runs in the background (daemon mode):

```
Terminal

↓

Start nginx

↓

nginx goes to background

↓

Terminal thinks process finished

↓

Container exits ❌
```

Containers are designed to keep running **only while the main process is running in the foreground**.

With:

```dockerfile
CMD ["nginx", "-g", "daemon off;"]
```

Nginx stays attached to PID 1:

```
Container

↓

PID 1

↓

Nginx

↓

Running...

↓

Container stays alive ✅
```

If Nginx stops, PID 1 exits, and Docker automatically stops the container.

---

# What Docker builds internally

```
FROM nginx:alpine
        │
        ▼
Pull Base Image
        │
        ▼
Create Temporary Container
        │
        ▼
RUN rm -rf ...
        │
        ▼
Save New Layer
        │
        ▼
Create Temporary Container
        │
        ▼
COPY Website
        │
        ▼
Save New Layer
        │
        ▼
Store Metadata (EXPOSE)
        │
        ▼
Store Default Command (CMD)
        │
        ▼
Final Image
        │
        ▼
docker run
        │
        ▼
Create Container
        │
        ▼
Run nginx
        │
        ▼
Serve Website
```
