//go:build firstrun

package flnd

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flokiorg/flnd/lnrpc/neutrinorpc"
	"github.com/flokiorg/go-flokicoin/chaincfg"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// TestFirstRun starts a node on mainnet the way a new tWallet does: with an
// empty data folder and no peers given. It passes once the node has a peer, has
// stored block headers and filter headers, and has fetched one block filter.
//
// It needs the internet, port 15212 open, and flnd's neutrinorpc build tag.
// FIRSTRUN_ADDPEERS, a comma-separated list, gives it peers all the same: that
// run tests the nodes, not the start addresses.
func TestFirstRun(t *testing.T) {
	const limit = 25 * time.Minute

	cfg := &ServiceConfig{
		Walletdir:         t.TempDir(),
		Network:           &chaincfg.MainNetParams,
		ConnectionTimeout: time.Minute,
		DebugLevel:        "info",
		Feeurl:            "https://lokichain.info/api/v1/fees/recommended",
	}
	if peers := os.Getenv("FIRSTRUN_ADDPEERS"); peers != "" {
		cfg.AddPeers = strings.Split(peers, ",")
	}
	t.Logf("peers given: %v", cfg.AddPeers)

	svc := New(context.Background(), cfg)
	t.Cleanup(svc.Stop)
	t.Cleanup(func() {
		if t.Failed() {
			logNodeOutput(t, cfg.Walletdir)
		}
	})

	deadline := time.Now().Add(limit)

	// The node takes a moment to answer. The new seed is never printed.
	for {
		_, _, err := svc.CreateWallet("first-run-test")
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("couldn't create a wallet: %v", err)
		}
		time.Sleep(2 * time.Second)
	}
	t.Log("wallet created")

	conn, macPath := nodeConnection(t, svc)
	node := neutrinorpc.NewNeutrinoKitClient(conn)

	var (
		sawPeer    bool
		lastHeight int32
		lastErr    error
	)
	for time.Now().Before(deadline) {
		time.Sleep(5 * time.Second)

		mac, err := readMacaroon(macPath)
		if err != nil {
			lastErr = err
			continue
		}
		ctx := metadata.NewOutgoingContext(
			context.Background(), metadata.Pairs("macaroon", mac),
		)

		status, err := nodeStatus(ctx, node)
		if err != nil {
			lastErr = err
			continue
		}
		if len(status.GetPeers()) > 0 && !sawPeer {
			sawPeer = true
			t.Logf("first peer: %v", status.GetPeers())
		}

		// The height is the lower of the block headers' and the filter
		// headers' height, so above zero both are being stored.
		if status.GetBlockHeight() == lastHeight {
			continue
		}
		lastHeight = status.GetBlockHeight()
		t.Logf("block and filter headers up to %d", lastHeight)

		filter, err := nodeFilter(ctx, node, status.GetBlockHash())
		if err != nil {
			lastErr = err
			t.Logf("no filter for block %d yet: %v", lastHeight, err)
			continue
		}
		t.Logf("filter of block %d: %d bytes", lastHeight, len(filter))

		if sawPeer && len(filter) > 0 {
			return
		}
	}

	t.Fatalf("not ready after %v: peer found: %v, headers up to %d, "+
		"last error: %v", limit, sawPeer, lastHeight, lastErr)
}

// nodeConnection returns the running node's connection and macaroon path.
func nodeConnection(t *testing.T, svc *Service) (*grpc.ClientConn, string) {
	t.Helper()

	svc.cmux.Lock()
	defer svc.cmux.Unlock()

	if svc.daemon == nil {
		t.Fatal("the node stopped after the wallet was created")
	}

	return svc.daemon.conn, svc.daemon.config.AdminMacPath
}

func nodeStatus(ctx context.Context, node neutrinorpc.NeutrinoKitClient) (
	*neutrinorpc.StatusResponse, error) {

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	return node.Status(ctx, &neutrinorpc.StatusRequest{})
}

func nodeFilter(ctx context.Context, node neutrinorpc.NeutrinoKitClient,
	hash string) ([]byte, error) {

	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	resp, err := node.GetCFilter(
		ctx, &neutrinorpc.GetCFilterRequest{Hash: hash},
	)
	if err != nil {
		return nil, err
	}

	return resp.GetFilter(), nil
}

// logNodeOutput prints the last lines of the node's own log.
func logNodeOutput(t *testing.T, dir string) {
	const keep = 60

	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "flnd.log" {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		var lines []string
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
			if len(lines) > keep {
				lines = lines[1:]
			}
		}
		t.Logf("the node's last log lines:\n%s", strings.Join(lines, "\n"))

		return nil
	})
}
