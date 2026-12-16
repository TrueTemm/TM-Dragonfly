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
	o := loadOps(path)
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
	if loadOps(path).is("Alex") {
		t.Fatal("revoked operator was restored")
	}
}
