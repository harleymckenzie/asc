package smoke

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func runDynamoDBSmoke(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.Command("go", append([]string{"run", "../../main.go", "dynamodb"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("command failed: %v\nOutput:\n%s", err, out)
	}
	if containsSortWarning(string(out)) {
		t.Fatalf("Test failed due to multiple sort fields: %s", out)
	}
	if containsAttributeError(string(out)) {
		t.Fatalf("Test failed due to attribute error: %s", out)
	}
	if containsMissingAttributeError(string(out)) {
		t.Fatalf("Test failed due to missing attribute error: %s", out)
	}
	t.Logf("asc dynamodb %s output:\n%s", strings.Join(args, " "), out)
}

// TestDynamoDBLsSmoke runs 'asc dynamodb ls' with each flag set and prints the output for manual inspection.
func TestDynamoDBLsSmoke(t *testing.T) {
	if os.Getenv("SMOKE") != "1" {
		t.Skip("skipping smoke test; set SMOKE=1 to run")
	}
	for _, args := range [][]string{
		{"ls"},
		{"ls", "-c", "-i", "-S"},
		{"ls", "-s"},
		{"ls", "-n"},
		{"ls", "-C", "-r"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			runDynamoDBSmoke(t, args...)
		})
	}
}

// TestDynamoDBShowSmoke runs 'asc dynamodb show' and prints the output for manual inspection.
func TestDynamoDBShowSmoke(t *testing.T) {
	if os.Getenv("SMOKE") != "1" {
		t.Skip("skipping smoke test; set SMOKE=1 to run")
	}
	tableName := os.Getenv("SMOKE_DYNAMODB_TABLE")
	if tableName == "" {
		t.Skip("set SMOKE_DYNAMODB_TABLE to a table name to run this test")
	}
	runDynamoDBSmoke(t, "show", tableName)
}
