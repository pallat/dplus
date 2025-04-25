package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/pallat/dplus/language"
)

type StringFunc func() string

func (s StringFunc) String() string {
	return s()
}

func PrintString(s fmt.Stringer) {
	fmt.Println(s.String())
}

type busy struct {
	busy int
	mux  sync.Mutex
}

var wg sync.WaitGroup

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	db, err := sql.Open("mysql", "root:my-secret-pw@/mydb")
	if err != nil {
		panic(err)
	}

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()

	r.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello world")
	})

	storage := language.NewStorage(db)
	handler := language.NewHandler(storage)
	r.POST("/languages", handler.SaveLanguage)

	srv := http.Server{
		Addr:    ":" + os.Getenv("PORT"),
		Handler: r,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	chIdle := make(chan struct{})

	go func() {
		<-ctx.Done()
		cancel()

		ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()

		if err := srv.Shutdown(ctx); err != nil {
			slog.Error(err.Error())
			os.Exit(1)
		}
		chIdle <- struct{}{}
	}()

	slog.Debug("serving on :" + os.Getenv("PORT"))
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		slog.Error(err.Error())
	}

	<-chIdle
	slog.Debug("bye")
}

func access(b busy, i int) {
	b.mux.Lock()
	b.busy = i
	b.mux.Unlock()
	wg.Done()
}

func fibonacci(ch chan int) {
	a, b := 0, 1
	for {
		ch <- a
		a, b = b, a+b
	}
}

func slow(ch chan struct{}, i int) {
	time.Sleep(time.Millisecond * 100)
	fmt.Println(i)
	ch <- struct{}{}
}

type handler struct{}

func (handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusCreated)
	io.WriteString(w, "Hello, world!\n")
}

type Int int

func (i Int) String() string {
	return strconv.Itoa(int(i))
}

type String string

func (s *String) Lower() {
	*s = String(strings.ToLower(string(*s)))
}

type counterfunc func() int

type char byte

func newCounter() counterfunc {
	n := 0
	return func() int {
		n++
		return n
	}
}

func add(i *int, n int) {
	*i += n
}

func function(p *int) {
	fmt.Printf("%p %p %v\n", &p, p, *p)
}

func couple(s string) (r []string) {
	for s := append([]rune(s), '*'); len(s) > 1; s = s[2:] {
		r = append(r, string(s[:2]))
	}
	return
}

func reverse(list [4]int) [4]int {
	var r [4]int
	for i := 0; i < len(list); i++ {
		r[i] = list[len(list)-1-i]
	}
	return r
}

func mounthlyInstallment(loanAmount, interestRate, loanTerm float64) float64 {
	return ((float64(loanAmount) * float64(interestRate) * float64(loanTerm)) + float64(loanAmount)) / float64(loanTerm*12)
}

func addx[T int | float64](a, b T) T {
	return a + b
}

func addInt(a, b int) int {
	return a + b
}

func addFloat64(a, b float64) float64 {
	return a + b
}
