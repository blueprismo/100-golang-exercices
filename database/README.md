# Database & CRUD API (090–100)

Connect Go to MongoDB using **MongoDB Go Driver v2** (`go.mongodb.org/mongo-driver/v2`) and build a complete CRUD REST API step-by-step with **Fiber v3** (`github.com/gofiber/fiber/v3`).

> **Setup:** Create a `.env` file in the exercise directory (or export `MONGODB_URI` in your shell) pointing to a local MongoDB Docker container or MongoDB Atlas cluster:
> ```bash
> docker run -d --name mongo -p 27017:27017 mongo:latest
> export MONGODB_URI="mongodb://localhost:27017"
> ```

- [090 — MongoDB Connection Setup](090/README.md)
- [091 — MongoDB Collections](091/README.md)
- [092 — BSON and Document Insertion](092/README.md)
- [093 — Document Queries and Unmarshaling](093/README.md)
- [094 — Bulk Insert Operations](094/README.md)
- [095 — MongoDB Aggregation Pipeline](095/README.md)
- [096 — Fiber v3 Web Framework Basics](096/README.md)
- [097 — API Data Retrieval with Parameters](097/README.md)
- [098 — API Data Creation with POST](098/README.md)
- [099 — API Data Updates with PUT](099/README.md)
- [100 — Complete CRUD API with DELETE](100/README.md)
