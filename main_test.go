package main

import (
	"context"
	"errors"
	"fmt"
	"testing"

	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

func TestMainServeSuccess(t *testing.T) {
	oldServe := serveProvider
	oldFatal := fatalLog
	t.Cleanup(func() {
		serveProvider = oldServe
		fatalLog = oldFatal
	})

	serveCalled := false
	serveProvider = func(ctx context.Context, providerFunc func() frameworkprovider.Provider, opts providerserver.ServeOpts) error {
		serveCalled = true
		if providerFunc() == nil {
			t.Errorf("provider factory returned nil")
		}
		if opts.Address != "registry.terraform.io/gmcintire/towerops" {
			t.Errorf("unexpected provider address: %q", opts.Address)
		}
		return nil
	}
	fatalLog = func(v ...any) {
		t.Errorf("fatal should not be called: %v", v)
	}

	main()
	if !serveCalled {
		t.Fatalf("serve was not called")
	}
}

func TestMainServeError(t *testing.T) {
	oldServe := serveProvider
	oldFatal := fatalLog
	t.Cleanup(func() {
		serveProvider = oldServe
		fatalLog = oldFatal
	})

	serveProvider = func(ctx context.Context, providerFunc func() frameworkprovider.Provider, opts providerserver.ServeOpts) error {
		return errors.New("serve failed")
	}
	fatalCalled := false
	fatalLog = func(v ...any) {
		fatalCalled = true
		if got := fmt.Sprint(v...); got != "serve failed" {
			t.Errorf("fatal message = %q", got)
		}
	}

	main()
	if !fatalCalled {
		t.Fatalf("fatal was not called")
	}
}
