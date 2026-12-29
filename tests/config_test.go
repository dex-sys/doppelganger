package tests

import (
	"strings"
	"testing"

	"doppelganger/config"
)

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     config.Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "ValidFlood",
			cfg: config.Config{
				URL:        "http://example.com",
				Method:     "GET",
				Threads:    1,
				AttackType: "flood",
				Repeat:     1,
				Timeout:    10,
			},
			wantErr: false,
		},
		{
			name: "ValidLastByte",
			cfg: config.Config{
				URL:        "http://example.com",
				Method:     "GET",
				Threads:    1,
				AttackType: "lastbyte",
				Repeat:     1,
				Timeout:    10,
			},
			wantErr: false,
		},
		{
			name: "ValidH2",
			cfg: config.Config{
				URL:        "http://example.com",
				Method:     "GET",
				Threads:    1,
				AttackType: "h2",
				Repeat:     1,
				Timeout:    10,
			},
			wantErr: false,
		},
		{
			name: "MissingURLAndReqFile",
			cfg: config.Config{
				Method:     "GET",
				Threads:    1,
				AttackType: "flood",
				Repeat:     1,
				Timeout:    10,
			},
			wantErr: true,
			errMsg:  "you must specify a --url or a --req file",
		},
		{
			name: "InvalidThreads",
			cfg: config.Config{
				URL:        "http://example.com",
				Method:     "GET",
				Threads:    0,
				AttackType: "flood",
				Repeat:     1,
				Timeout:    10,
			},
			wantErr: true,
			errMsg:  "threads must be greater than 0",
		},
		{
			name: "InvalidTimeout",
			cfg: config.Config{
				URL:        "http://example.com",
				Method:     "GET",
				Threads:    1,
				AttackType: "flood",
				Repeat:     1,
				Timeout:    0,
			},
			wantErr: true,
			errMsg:  "timeout must be greater than 0",
		},
		{
			name: "InvalidAttackType",
			cfg: config.Config{
				URL:        "http://example.com",
				Method:     "GET",
				Threads:    1,
				AttackType: "invalid",
				Repeat:     1,
				Timeout:    10,
			},
			wantErr: true,
			errMsg:  "invalid attack type",
		},
		{
			name: "InvalidRepeat",
			cfg: config.Config{
				URL:        "http://example.com",
				Method:     "GET",
				Threads:    1,
				AttackType: "flood",
				Repeat:     0,
				Timeout:    10,
			},
			wantErr: true,
			errMsg:  "repeat must be at least 1",
		},
		{
			name: "InvalidDelay",
			cfg: config.Config{
				URL:        "http://example.com",
				Method:     "GET",
				Threads:    1,
				AttackType: "flood",
				Repeat:     1,
				Timeout:    10,
				Delay:      -1,
			},
			wantErr: true,
			errMsg:  "delay must be non-negative",
		},
		{
			name: "ValidGrep",
			cfg: config.Config{
				URL:        "http://example.com",
				Method:     "GET",
				Threads:    1,
				AttackType: "flood",
				Repeat:     1,
				Timeout:    10,
				Grep:       "token=(.*)",
			},
			wantErr: false,
		},
		{
			name: "InvalidGrep",
			cfg: config.Config{
				URL:        "http://example.com",
				Method:     "GET",
				Threads:    1,
				AttackType: "flood",
				Repeat:     1,
				Timeout:    10,
				Grep:       "??", // Invalid regex
			},
			wantErr: true,
			errMsg:  "invalid grep regex",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil {
				if len(tt.errMsg) > 0 && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Config.Validate() error = %v, wantErrMsg %v", err, tt.errMsg)
				}
			}
		})
	}
}
