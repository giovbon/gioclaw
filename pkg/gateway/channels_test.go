package gateway

import (
	"sort"
	"testing"

	"github.com/sipeed/picoclaw/pkg/channels"
)

func TestRegisteredChannelFactories(t *testing.T) {
	names := channels.GetRegisteredFactoryNames()
	sort.Strings(names)

	want := []string{"mqtt", "pico", "pico_client", "telegram"}
	if len(names) != len(want) {
		t.Fatalf("registered channels = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("registered channels = %v, want %v", names, want)
		}
	}
}
