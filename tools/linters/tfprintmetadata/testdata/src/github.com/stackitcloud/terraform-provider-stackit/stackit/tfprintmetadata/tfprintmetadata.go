package tfprintmetadata

import (
	"testing"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/testutil"
)

func TestAccValid(t *testing.T) {
	testutil.PrintMetadata(t, testutil.AccTestMetadata{
		ProductId: "test-product",
	})
	_ = "something"
}

func TestAccEmpty(t *testing.T) { // want "tfprintmetadata: testutil.PrintMetadata must be called as the first thing in TestAccEmpty"
}

func TestAccMissing(t *testing.T) { // want "tfprintmetadata: testutil.PrintMetadata must be called as the first thing in TestAccMissing"
	_ = "something"
}

func TestAccCalledSecond(t *testing.T) { // want "tfprintmetadata: testutil.PrintMetadata must be called as the first thing in TestAccCalledSecond"
	_ = "first"
	testutil.PrintMetadata(t, testutil.AccTestMetadata{})
}

func TestUnitValid(t *testing.T) {
	_ = "not a TestAcc test, so no PrintMetadata required"
}
