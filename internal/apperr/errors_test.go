package apperr

import "testing"

func TestConfigErrorExitCode(t *testing.T) {
	err := Config(CodeConfigNotFound, "config file not found", map[string]string{"path": "/tmp/missing"})

	if err.ExitCode != 3 {
		t.Fatalf("expected config exit code 3, got %d", err.ExitCode)
	}
	if ExitCodeFor(err) != 3 {
		t.Fatalf("expected ExitCodeFor to return 3, got %d", ExitCodeFor(err))
	}
}

func TestStableExitCodes(t *testing.T) {
	cases := map[string]struct {
		err  *AppError
		want int
	}{
		"GENERIC_ERROR": {Generic("failed"), 1},
		"USAGE_ERROR":   {Usage("bad args"), 2},
		"CONFIG_ERROR":  {Config(CodeConfigError, "bad config", nil), 3},
		"SOURCE_ERROR":  {Source(CodeSourceNotFound, "missing source", nil), 4},
		"SECRET_ERROR":  {Secret(CodeSecretMissing, "missing env", nil), 5},
		"OUTPUT_ERROR":  {Output("render failed"), 6},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := ExitCodeFor(tc.err); got != tc.want {
				t.Fatalf("expected %d, got %d", tc.want, got)
			}
		})
	}
}
