package main

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/certimate-go/certimate/pkg/core"
	upstream "github.com/go-acme/lego/v5/providers/dns/scaleway"
)

const (
	providerType = "scaleway-dns"
	accessType   = "scaleway-dns"
)

type accessConfig struct {
	ScwSecretKey setting `json:"scwSecretKey"`
	ScwProjectId setting `json:"scwProjectId"`
}

func (c accessConfig) validate() error {
	return nil
}

type providerConfig struct {
	dnsSettings
	ScwAccessKey   setting `json:"scwAccessKey"`
	ScwHttpTimeout setting `json:"scwHttpTimeout"`
}

func newChallenger(access accessConfig, opts providerConfig) (core.ACMEChallenger, error) {
	if err := access.validate(); err != nil {
		return nil, err
	}
	values := map[string]string{
		"SCW_SECRET_KEY":   string(access.ScwSecretKey),
		"SCW_PROJECT_ID":   string(access.ScwProjectId),
		"SCW_ACCESS_KEY":   string(opts.ScwAccessKey),
		"SCW_HTTP_TIMEOUT": string(opts.ScwHttpTimeout),
	}
	if opts.TTL > 0 {
		values["SCW_TTL"] = strconv.Itoa(opts.TTL)
	}
	restore, err := withEnvironment(values)
	if err != nil {
		return nil, err
	}
	defer restore()
	return upstream.NewDNSProvider()
}

func (*server) RuntimeConfig(context.Context) (json.RawMessage, error) {
	defaults := upstream.NewDefaultConfig()
	return json.Marshal(map[string]any{
		"propagation_timeout_seconds":          defaults.PropagationTimeout / time.Second,
		"propagation_polling_interval_seconds": defaults.PollingInterval / time.Second,
		"sequential":                           false,
		"sequence_interval_seconds":            0,
	})
}
