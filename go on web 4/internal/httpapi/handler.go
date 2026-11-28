package httpapi

import (
    "encoding/json"
    "errors"
    "net/http"
    "strings"

    "github.com/jackc/pgx/v5"
    "kt4-cache-service/internal/cache"
    "kt4-cache-service/internal/database"
)

type Handler struct {
    db *database.Store
    cache *cache.Cache
}

func New(db *database.Store, memory *cache.Cache) http.Handler {
    h := &Handler{db: db, cache: memory}
    mux := http.NewServeMux()
    mux.HandleFunc("/", h.index)
    mux.HandleFunc("/api/messages/", h.getMessage)
    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
    })
    return mux
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        http.NotFound(w, r)
        return
    }
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    _, _ = w.Write([]byte(page))
}

func (h *Handler) getMessage(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    id := strings.TrimPrefix(r.URL.Path, "/api/messages/")
    if id == "" || strings.Contains(id, "/") {
        http.Error(w, "id is required", http.StatusBadRequest)
        return
    }

    if payload, ok := h.cache.Get(id); ok {
        w.Header().Set("Content-Type", "application/json")
        w.Header().Set("X-Cache", "HIT")
        _, _ = w.Write(payload)
        return
    }

    payload, err := h.db.Get(r.Context(), id)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            http.Error(w, "not found", http.StatusNotFound)
            return
        }
        http.Error(w, "database error", http.StatusInternalServerError)
        return
    }
    h.cache.Set(id, payload)
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("X-Cache", "MISS")
    _, _ = w.Write(payload)
}

const page = `<!doctype html>
<html lang="ru">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Поиск сообщения</title>
<style>
body{font:16px Arial;max-width:760px;margin:40px auto;padding:0 16px;background:#f5f5f5}
input,button{font:inherit;padding:10px}pre{white-space:pre-wrap;background:#fff;padding:16px;border-radius:8px}
</style></head>
<body><h1>Поиск данных по ID</h1>
<form id="f"><input id="id" placeholder="Введите ID" required><button>Найти</button></form>
<pre id="result">Результат появится здесь</pre>
<script>
document.getElementById('f').addEventListener('submit', async e => {
 e.preventDefault();
 const id = document.getElementById('id').value.trim();
 const out = document.getElementById('result');
 try {
   const response = await fetch('/api/messages/' + encodeURIComponent(id));
   const text = await response.text();
   if (!response.ok) throw new Error(text);
   out.textContent = JSON.stringify(JSON.parse(text), null, 2);
 } catch (err) { out.textContent = 'Ошибка: ' + err.message; }
});
</script></body></html>`
