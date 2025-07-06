The **`context`** object in Go is a standard mechanism for **propagating deadlines, cancellation signals, and request-scoped values** across API boundaries—in a way that's both structured and type-safe.

### How does it fit into `net/http`?

Starting from Go 1.7, the standard library's `net/http` package tightly integrates with the `context` package (found in `context`). Specifically:

- Every incoming HTTP request handled via `http.Request` has a **context** object attached (the `Request.Context()` method).
- **Handlers** can use this `context` to:
  - Cancel ongoing operations if the client disconnects or the request is otherwise terminated.
  - Pass request-scoped values to lower layers (database queries, etc.) without resorting to global variables.

### Example: Using Context in a Handler

```go
func myHandler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context() // Get the context associated with the request

    select {
    case result := <-doSomeWork(ctx):
        fmt.Fprintf(w, "Result: %v", result)
    case <-ctx.Done():
        http.Error(w, "Request canceled", http.StatusRequestTimeout)
        return
    }
}
```

### Features of `context` in `net/http`:

- **Cancellation**: If the client drops the connection, Go will call `cancel()` on the context automatically. Your server code can listen on `ctx.Done()` to stop unnecessary work.
- **Timeouts/Deadlines**: You can set deadlines/timeouts using `context.WithTimeout()`. This helps prevent resource leaks.
- **Values**: You can stash per-request values (like user ID, authorization scopes, etc.) using context. Access them downstream with `ctx.Value(key)`.

### Common Usage Patterns

- **Passing context to DB/HTTP clients**: Most modern Go libraries (like `database/sql`, `http.Client`) accept context objects. Pass `r.Context()` to them so cancellation/timeout propagates.
    ```go
    db.QueryContext(r.Context(), "SELECT ...")
    httpClient.Do(req.WithContext(r.Context()))
    ```

- **Augmenting context with your own data**:
    ```go
    ctx := context.WithValue(r.Context(), "userID", uid)
    ```

---

**TL;DR**: The `context` in `net/http` is a mini "request lifecycle manager," letting you react to cancellations, timeouts, and pass request-local data around—all in a type-safe, non-global way. Use it whenever you’re doing anything slow or need to share context between middlewares and handlers.