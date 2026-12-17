package loadtest

import (
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

type Report struct {
	TotalTime     time.Duration
	TotalRequests int
	StatusCodes   map[int]int
	Errors        int
}

func (r Report) Print(w io.Writer) {
	fmt.Fprintln(w, "========== RELATÓRIO ==========")
	fmt.Fprintf(w, "Tempo total:              %s\n", r.TotalTime.Round(time.Millisecond))
	fmt.Fprintf(w, "Total de requests:        %d\n", r.TotalRequests)
	fmt.Fprintf(w, "Requests com status 200:  %d\n", r.StatusCodes[http.StatusOK])

	codes := []int{}
	for code := range r.StatusCodes {
		if code != http.StatusOK {
			codes = append(codes, code)
		}
	}
	sort.Ints(codes)

	fmt.Fprintln(w, "Outros status HTTP:")
	if len(codes) == 0 {
		fmt.Fprintln(w, "  nenhum")
	}
	for _, code := range codes {
		fmt.Fprintf(w, "  %d: %d\n", code, r.StatusCodes[code])
	}
	fmt.Fprintf(w, "Erros (sem resposta HTTP): %d\n", r.Errors)
	fmt.Fprintln(w, "===============================")
}
