package commands

import "testing"

func TestRebuildBrokerMetadataFlags(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want bool
	}{
		{"default", nil, true},
		{"new flag", []string{"--use-broker-meta=false"}, false},
		{"old flag", []string{"--use-meta=false"}, false},
		{"last flag wins", []string{"--use-meta=false", "--use-broker-meta=true"}, true},
		{"old flag last", []string{"--use-broker-meta=false", "--use-meta=true"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flags := rebuildCmd.Flags()
			for _, name := range []string{"use-meta", "use-broker-meta"} {
				if flag := flags.Lookup(name); flag != nil {
					if err := flag.Value.Set("true"); err != nil {
						t.Fatal(err)
					}
					flag.Changed = false
				}
			}
			if err := flags.Set("brokers", "1"); err != nil {
				t.Fatal(err)
			}
			if err := flags.Parse(tc.args); err != nil {
				t.Fatal(err)
			}
			if got := rebuildParamsFromCmd(rebuildCmd).useMetadata; got != tc.want {
				t.Errorf("useMetadata = %v, want %v", got, tc.want)
			}
		})
	}
}
