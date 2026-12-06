package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// The encoded DNS query requests an A record for example.com. Verify the
// response header because sing-box tools fetch also prints HTTP error bodies.
const vlessDNSProbeURL = "https://1.1.1.1/dns-query?dns=AAABAAABAAAAAAAAB2V4YW1wbGUDY29tAAABAAE"

func selectVLESSNode(dataDir, bootstrap string, nodes []vlessNode) (string, error) {
	config, err := os.CreateTemp(dataDir, ".vless-probe.*.json")
	if err != nil {
		return "", err
	}
	defer os.Remove(config.Name())
	outbounds := make([]map[string]any, 0, len(nodes))
	for _, node := range nodes {
		outbounds = append(outbounds, node.outbound)
	}
	err = json.NewEncoder(config).Encode(map[string]any{
		"outbounds": outbounds,
		"dns": map[string]any{
			"servers": []map[string]any{{"type": "udp", "tag": "local-dns", "server": bootstrap}},
		},
		"route": map[string]any{"default_domain_resolver": "local-dns"},
	})
	closeErr := config.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	for i, node := range nodes {
		if ctx.Err() != nil {
			fmt.Fprintf(os.Stderr, "Skipped %d VLESS node(s): overall DoH probe time limit reached.\n", len(nodes)-i)
			break
		}
		fmt.Fprintf(os.Stderr, "VLESS DoH [%d/%d] checking %q\n", i+1, len(nodes), node.displayURL)
		probeCtx, stop := context.WithTimeout(ctx, 4*time.Second)
		result, err := exec.CommandContext(probeCtx, "sing-box", "tools", "fetch", "-c", config.Name(), "-o", node.tag, vlessDNSProbeURL).Output()
		timedOut := probeCtx.Err() == context.DeadlineExceeded
		stop()
		switch {
		case err == nil && len(result) >= 12 && binary.BigEndian.Uint16(result[:2]) == 0 &&
			result[2]&0x80 != 0 && result[3]&0x0f == 0 && binary.BigEndian.Uint16(result[6:8]) > 0:
			fmt.Fprintf(os.Stderr, "VLESS DoH [%d/%d] OK (selected).\n", i+1, len(nodes))
			if remaining := len(nodes) - i - 1; remaining > 0 {
				fmt.Fprintf(os.Stderr, "Skipped %d VLESS node(s): a working node was selected.\n", remaining)
			}
			return node.tag, nil
		case timedOut:
			fmt.Fprintf(os.Stderr, "VLESS DoH [%d/%d] failed: timed out.\n", i+1, len(nodes))
		case err != nil:
			fmt.Fprintf(os.Stderr, "VLESS DoH [%d/%d] failed: sing-box fetch: %v.\n", i+1, len(nodes), err)
		default:
			fmt.Fprintf(os.Stderr, "VLESS DoH [%d/%d] failed: no valid DNS answer.\n", i+1, len(nodes))
		}
	}
	return "", fmt.Errorf("no VLESS subscription node answered the DNS over HTTPS probe")
}
