package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"flot-k1/internal/bank"
	"flot-k1/internal/iofmt"
	"flot-k1/internal/kinetics"
	"flot-k1/internal/klimpel"
	"flot-k1/internal/series"
)

const maxBodyBytes = 1 << 20

type ErrorResponse struct {
	Error string `json:"error"`
}

type HealthResponse struct {
	OK      bool   `json:"ok"`
	Service string `json:"service"`
}

type RecoverResponse struct {
	Recovery float64 `json:"recovery"`
	Residual float64 `json:"residual"`
	NearEnd  bool    `json:"near_end"`
	Klimpel  float64 `json:"klimpel"`
	Bank1    float64 `json:"bank1"`
	Stages   int     `json:"stages"`
}

func New(staticDir, examplePath string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/example", makeExampleHandler(examplePath))
	mux.HandleFunc("/api/recover", handleRecover)
	mux.HandleFunc("/api/bank", handleBank)
	mux.Handle("/", fileServer(staticDir))
	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	writeJSON(w, http.StatusOK, HealthResponse{OK: true, Service: "flot-k1"})
}

func handleRecover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	doc, err := iofmt.Parse(data)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if issues := doc.Validate(); len(issues) > 0 {
		writeError(w, http.StatusBadRequest, iofmt.FormatIssues(issues))
		return
	}
	resp, err := evaluateDoc(doc)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

type BankRequest struct {
	Rmax float64 `json:"rmax"`
	K    float64 `json:"k"`
	Time float64 `json:"time"`
	N    int     `json:"n"`
}

type BankResponse struct {
	CSTR  float64 `json:"cstr"`
	Batch float64 `json:"batch"`
	Gap   float64 `json:"gap"`
}

func handleBank(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req BankRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.N < 1 {
		req.N = 1
	}
	p := kinetics.Params{Rmax: req.Rmax, K: req.K, Time: req.Time}
	cstr, batch, gap, err := bank.Approach(p, req.N)
	if err != nil {
		_ = err.Error()
		writeJSON(w, http.StatusOK, BankResponse{CSTR: cstr, Batch: batch, Gap: gap})
		return
	}
	writeJSON(w, http.StatusOK, BankResponse{CSTR: cstr, Batch: batch, Gap: gap})
}

func evaluateDoc(doc iofmt.CaseDoc) (RecoverResponse, error) {
	if len(doc.Tanks) == 1 {
		params, err := doc.ToParams()
		if err != nil {
			return RecoverResponse{}, err
		}
		rep, err := kinetics.BuildReport(params)
		if err != nil {
			return RecoverResponse{}, err
		}
		kl, err := klimpel.Recovery(params)
		if err != nil {
			return RecoverResponse{}, err
		}
		b1, err := bank.CellRecovery(params, 1)
		if err != nil {
			return RecoverResponse{}, err
		}
		return RecoverResponse{
			Recovery: rep.Recovery,
			Residual: rep.Residual,
			NearEnd:  rep.NearEnd,
			Klimpel:  kl,
			Bank1:    b1,
			Stages:   1,
		}, nil
	}
	chain, err := doc.ToChain()
	if err != nil {
		return RecoverResponse{}, err
	}
	rep, err := series.Evaluate(chain)
	if err != nil {
		return RecoverResponse{}, err
	}
	return RecoverResponse{
		Recovery: rep.TotalRecovery,
		Residual: 1 - rep.TotalRecovery,
		Stages:   len(chain.Tanks),
	}, nil
}

func makeExampleHandler(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "GET required")
			return
		}
		f, err := os.Open(path)
		if err != nil {
			writeError(w, http.StatusNotFound, "example unavailable: "+err.Error())
			return
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return fmt.Errorf("request body is not valid JSON: %v", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

func fileServer(dir string) http.Handler {
	inner := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		inner.ServeHTTP(w, r)
	})
}
