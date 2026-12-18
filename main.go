package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"syscall"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6/tf6server"

	"github.com/stackitcloud/terraform-provider-stackit/stackit"
)

var (
	// goreleaser configuration will override this value
	version string = "dev"
)

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "allows debugging the provider")
	flag.Parse()

	// When wanting to debug the Terraform provider you'll set the '-debug' flag and the provider will print out
	// something like this:
	// > Provider started, to attach Terraform set the TF_REATTACH_PROVIDERS env var:
	// > TF_REATTACH_PROVIDERS='{"registry.terraform.io/stackitcloud/stackit":{"Protocol":"grpc",...'
	// Then you'll have to set that env variable so the Terraform CLI will pick up your running debug provider instance.
	// https://developer.hashicorp.com/terraform/plugin/debugging#running-terraform-with-a-provider-in-debug-mode
	//
	// Since this process is not very intuitive we have some logic here which writes the value of the TF_REATTACH_PROVIDERS
	// variable the provider printed to stdout to a file in the user's home directory so one is able to automatically
	// pick up the env variable using some wrapper-script for the Terraform CLI.
	if debug {
		if err := serveDebug(version); err != nil {
			log.Fatal(err.Error())
		}

		return
	}

	err := providerserver.Serve(context.Background(), stackit.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/stackitcloud/stackit",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}

func serveDebug(version string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	filePath := filepath.Join(homeDir, ".stackit", "tf-debug-reattach.json")

	// create parent directory in case it doesn't exist
	if err := os.MkdirAll(filepath.Dir(filePath), 0o700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	r, w, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("failed to create pipe: %w", err)
	}

	origStdout := os.Stdout
	os.Stdout = w

	defer func() {
		os.Stdout = origStdout
		_ = w.Close()
		_ = r.Close()
		_ = os.Remove(filePath)
	}()

	go func() {
		re := regexp.MustCompile(`TF_REATTACH_PROVIDERS='([^']+)'`)
		scanner := bufio.NewScanner(r)

		for scanner.Scan() {
			line := scanner.Text()

			_, err := fmt.Fprintln(origStdout, line) // Keep stdout still visible in IDE/console
			if err != nil {
				return
			}

			if matches := re.FindStringSubmatch(line); len(matches) > 1 {
				_ = os.WriteFile(filePath, []byte(matches[1]), 0o600)
			}
		}

		if err := scanner.Err(); err != nil && !errors.Is(err, os.ErrClosed) {
			log.Printf("failed to read from pipe: %v", err)
		}
	}()

	return tf6server.Serve(
		"registry.terraform.io/stackitcloud/stackit",
		providerserver.NewProtocol6(stackit.New(version)()),
		tf6server.WithManagedDebug(),
		tf6server.WithManagedDebugStopSignals([]os.Signal{os.Interrupt, syscall.SIGTERM}),
	)
}
