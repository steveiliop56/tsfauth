package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/viper"
	"tailscale.com/client/local"
	"tailscale.com/tsnet"
)

type Config struct {
	Port     int
	Address  string
	Hostname string
	DataDir  string
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(log)

	cfg := Config{}

	v := viper.New()

	v.SetDefault("port", 3000)
	v.SetDefault("address", "0.0.0.0")
	v.SetDefault("hostname", "tsfauth")
	v.SetDefault("datadir", "./data")

	v.SetEnvPrefix("tsfauth")
	v.AutomaticEnv()

	slog.Info("read config")

	err := v.Unmarshal(&cfg)

	if err != nil {
		slog.Error("failed to read config", "err", err)
		os.Exit(1)
	}

	ts := new(tsnet.Server)
	ts.Hostname = cfg.Hostname
	ts.Dir = cfg.DataDir

	lc, err := ts.LocalClient()

	if err != nil {
		slog.Error("failed to setup tailscale client", "err", err)
		os.Exit(1)
	}

	slog.Info("starting server", "port", cfg.Port, "address", cfg.Address)

	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(rw http.ResponseWriter, r *http.Request) {
		rw.WriteHeader(http.StatusOK)
		rw.Write([]byte("OK"))
	})

	mux.HandleFunc("/auth", func(rw http.ResponseWriter, r *http.Request) {
		ip := getClientIP(r)

		slog.Info("got client ip", "ip", ip)

		whois, err := lc.WhoIs(r.Context(), ip)

		if err != nil {
			if errors.Is(err, local.ErrPeerNotFound) {
				slog.Error("not tailscale ip", "ip", ip)
				rw.WriteHeader(http.StatusForbidden)
				rw.Write([]byte("not tailscale ip"))
				return
			}

			slog.Error("failed to get whois", "err", err)
			rw.WriteHeader(http.StatusInternalServerError)
			rw.Write([]byte("not a tailscale ip"))
			return
		}

		slog.Info("node matching client ip", "node", whois.Node.ComputedName)

		rw.WriteHeader(http.StatusOK)
		rw.Write([]byte("OK"))
	})

	err = http.ListenAndServe(fmt.Sprintf("%s:%d", cfg.Address, cfg.Port), mux)

	if err != nil {
		slog.Error("failed to start server", "err", err)
		os.Exit(1)
	}
}

func getClientIP(r *http.Request) string {
	xfor := r.Header.Get("x-forwarded-for")

	if xfor == "" {
		return r.RemoteAddr
	}

	if !strings.Contains(xfor, ", ") {
		return xfor
	}

	xforp := strings.Split(xfor, ", ")

	if len(xforp) < 2 {
		return xforp[0]
	}

	return xforp[1]
}
