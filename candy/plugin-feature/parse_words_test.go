package feature

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	sdk "github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"google.golang.org/grpc"
)

// noHost is a reverse channel with no host behind it: the loader-threaded leg answers an error, so
// the parse runs with an empty registry snapshot.
type noHost struct{ pb.ExecutorServiceClient }

func (noHost) HostBuild(context.Context, *pb.HostBuildRequest, ...grpc.CallOption) (*pb.HostBuildReply, error) {
	return nil, errors.New("no host")
}

// TestCandyParseDocReturnsTheWords pins that the feature command's parse seam hands the scan the
// words a manifest writes, each with its line (DESIGN D-PLUG-4).
func TestCandyParseDocReturnsTheWords(t *testing.T) {
	manifest := filepath.Join(t.TempDir(), "charly.yml")
	body := "demo:\n    candy:\n        description: a candy\n        plan:\n            - run: install\n              package: {package: ripgrep}\n"
	if err := os.WriteFile(manifest, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	exec := sdk.NewInProcExecutor(noHost{})
	c, words, err := candyParseDoc(context.Background(), exec)(manifest)
	if err != nil {
		t.Fatal(err)
	}
	want := []spec.WordUse{{Class: "kind", Word: "candy", Line: 2}, {Class: "verb", Word: "package", Line: 6}}
	if c.Name != "demo" || !reflect.DeepEqual(words, want) {
		t.Errorf("candy = %q, words = %+v; want demo, %+v", c.Name, words, want)
	}
}
