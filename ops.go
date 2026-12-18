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
	"sort"
	"strings"
	"sync"
)

type ops struct {
	mu   sync.RWMutex
	path string
	set  map[string]string // lower -> display nick
}

func loadOps(path string) (*ops, error) {
	o := &ops{path: path, set: map[string]string{}}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, l := range strings.Split(string(data), "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "-"))
		if l == "" || strings.HasPrefix(l, "#") || strings.HasSuffix(l, ":") {
			continue
		}
		o.set[strings.ToLower(l)] = l
	}
	return o, nil
}

func (o *ops) is(name string) bool {
	o.mu.RLock()
	defer o.mu.RUnlock()
	_, ok := o.set[strings.ToLower(name)]
	return ok
}

func (o *ops) add(name string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	key := strings.ToLower(name)
	previous, existed := o.set[key]
	o.set[key] = name
	if err := o.save(); err != nil {
		if existed {
			o.set[key] = previous
		} else {
			delete(o.set, key)
		}
		return err
	}
	return nil
}

func (o *ops) remove(name string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	key := strings.ToLower(name)
	previous, existed := o.set[key]
	delete(o.set, key)
	if err := o.save(); err != nil {
		if existed {
			o.set[key] = previous
		}
		return err
	}
	return nil
}

func (o *ops) save() error {
	var b strings.Builder
	names := make([]string, 0, len(o.set))
	for _, name := range o.set {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		b.WriteString("- " + name + "\n")
	}
	file, err := os.CreateTemp(filepath.Dir(o.path), ".ops-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := file.Chmod(0o644); err != nil {
		return err
	}
	if _, err := file.WriteString(b.String()); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), o.path)
}
