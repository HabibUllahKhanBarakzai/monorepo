-- The LangGraph checkpointer runs its own DDL and must never race the Go
-- service's migrations, so it gets a separate database rather than a schema
-- inside the app database.
CREATE DATABASE preloved_langgraph OWNER preloved;
