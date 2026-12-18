/*
 _____               _____
|_   _| __ _   _  __|_   _|__ _ __ ___  _ __ ___
  | || '__| | | |/ _ \| |/ _ \ '_ ` _ \| '_ ` _ \
  | || |  | |_| |  __/| |  __/ | | | | | | | | | |
  |_||_|   \__,_|\___||_|\___|_| |_| |_|_| |_| |_|

 _____ __  __       ____                               __ _
|_   _|  \/  |     |  _ \ _ __ __ _  __ _  ___  _ __  / _| |_   _
  | | | |\/| |_____| | | | '__/ _` |/ _` |/ _ \| '_ \| |_| | | | |
  | | | |  | |_____| |_| | | | (_| | (_| | (_) | | | |  _| | |_| |
  |_| |_|  |_|     |____/|_|  \__,_|\__, |\___/|_| |_|_| |_|\__, |
                                    |___/                   |___/

@author TrueTemm
@link   https://github.com/TrueTemm
TM-Dragonfly Project
*/

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOperatorSaveFailureKeepsPermissions(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "ops.yml")
	o, err := loadOps(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := o.add("Alex"); err != nil {
		t.Fatal(err)
	}
	o.path = filepath.Join(root, "missing", "ops.yml")
	if err := o.add("Steve"); err == nil || o.is("Steve") {
		t.Fatal("failed save granted operator")
	}
	if err := o.remove("alex"); err == nil || !o.is("Alex") {
		t.Fatal("failed save revoked operator")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "- Alex\n" {
		t.Fatalf("saved operators = %q, %v", data, err)
	}
	o.path = path
	if err := o.remove("alex"); err != nil {
		t.Fatal(err)
	}
	restored, err := loadOps(path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.is("Alex") {
		t.Fatal("revoked operator was restored")
	}
}

func TestOperatorRenameFailurePreservesDestination(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "ops.yml")
	if err := os.Mkdir(path, 0755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(path, "keep")
	if err := os.WriteFile(sentinel, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	o := &ops{path: path, set: map[string]string{}}
	if err := o.add("Alex"); err == nil || o.is("Alex") {
		t.Fatal("failed rename granted operator")
	}
	if data, err := os.ReadFile(sentinel); err != nil || string(data) != "keep" {
		t.Fatalf("destination changed: %q, %v", data, err)
	}
	files, err := os.ReadDir(root)
	if err != nil || len(files) != 1 {
		t.Fatalf("temporary file left behind: %v, %v", files, err)
	}
}

func TestOperatorReadErrorsAreReported(t *testing.T) {
	root := t.TempDir()
	if _, err := loadOps(root); err == nil {
		t.Fatal("directory accepted as operator file")
	}
	o, err := loadOps(filepath.Join(root, "missing.yml"))
	if err != nil || len(o.set) != 0 {
		t.Fatalf("missing operator file = %v, %v", o, err)
	}
	path := filepath.Join(root, "ops.yml")
	if err := os.WriteFile(path, []byte("- Alex\n"), 0644); err != nil {
		t.Fatal(err)
	}
	o, err = loadOps(path)
	if err != nil || !o.is("alex") {
		t.Fatalf("saved operator was not loaded: %v", err)
	}
}
