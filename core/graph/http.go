package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"gguix/core"
)

// Handler serves the graph API (mounted by gguix/core/server):
//
//	GET /api/graph?size=small|large   -> Graph
//	GET /api/graph/nodes/{id}         -> Detail | 404
//	PUT /api/graph/nodes/{id}         -> Detail | 422 core.ValidationError (body: Edit)
func Handler(svc Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/graph", func(w http.ResponseWriter, r *http.Request) {
		g, err := svc.Graph(r.Context(), r.URL.Query().Get("size"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, g)
	})
	mux.HandleFunc("GET /api/graph/nodes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		d, err := svc.Detail(r.Context(), id)
		respond(w, d, err)
	})
	mux.HandleFunc("PUT /api/graph/nodes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		var e Edit
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		e.ID = id
		d, err := svc.Update(r.Context(), e)
		respond(w, d, err)
	})
	return mux
}

func respond(w http.ResponseWriter, d Detail, err error) {
	var ve *core.ValidationError
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, d)
	case errors.Is(err, ErrNotFound):
		writeErr(w, http.StatusNotFound, err)
	case errors.As(err, &ve):
		writeJSON(w, http.StatusUnprocessableEntity, ve)
	default:
		writeErr(w, http.StatusInternalServerError, err)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

// Client is the HTTP Service, talking to Handler.
type Client struct {
	base string
	http *http.Client
}

// NewClient returns a client for the server at baseURL.
func NewClient(baseURL string) *Client {
	return &Client{base: strings.TrimRight(baseURL, "/"), http: &http.Client{}}
}

func (c *Client) Graph(ctx context.Context, size string) (Graph, error) {
	var g Graph
	err := c.do(ctx, http.MethodGet, "/api/graph?size="+size, nil, &g)
	return g, err
}

func (c *Client) Detail(ctx context.Context, id int64) (Detail, error) {
	var d Detail
	err := c.do(ctx, http.MethodGet, "/api/graph/nodes/"+strconv.FormatInt(id, 10), nil, &d)
	return d, err
}

func (c *Client) Update(ctx context.Context, e Edit) (Detail, error) {
	var d Detail
	err := c.do(ctx, http.MethodPut, "/api/graph/nodes/"+strconv.FormatInt(e.ID, 10), e, &d)
	return d, err
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var rd *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	var req *http.Request
	var err error
	if rd != nil {
		req, err = http.NewRequestWithContext(ctx, method, c.base+path, rd)
	} else {
		req, err = http.NewRequestWithContext(ctx, method, c.base+path, nil)
	}
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return json.NewDecoder(resp.Body).Decode(out)
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusUnprocessableEntity:
		ve := &core.ValidationError{}
		if err := json.NewDecoder(resp.Body).Decode(ve); err != nil {
			return err
		}
		return ve
	}
	var e struct {
		Error string `json:"error"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&e)
	return fmt.Errorf("graph api: %s: %s", resp.Status, e.Error)
}
