package trie

import (
	"bufio"
	"unicode/utf8"

	"github.com/michaelgov-ctrl/bored_search/ui"
)

/*
	much of this is pulled from:
	https://github.com/dghubble/trie/blob/main/rune_trie.go
*/

// var errEndOfTrie = errors.New("end of")

type Trie struct {
	value    any
	keys     []rune
	children map[rune]*Trie
}

func NewTrie() *Trie {
	return new(Trie)
}

// words pulled from here:
// https://github.com/dwyl/english-words/tree/master
// the embeded files should probably be reorganized from `ui`
func (t *Trie) LoadFromFS() (*Trie, error) {
	file, err := ui.Files.Open("assets/words.txt")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		t.Put(scanner.Text(), 1)
	}
	if err := scanner.Err(); err != nil {
		return t, err
	}

	return t, nil
}

func (trie *Trie) Get(key string) any {
	node := trie
	for _, r := range key {
		node = node.children[r]
		if node == nil {
			return nil
		}
	}
	return node.value
}

func (t *Trie) Put(key string, value any) bool {
	node := t
	for _, r := range key {
		if node.children == nil {
			node.children = make(map[rune]*Trie)
		}
		child := node.children[r]
		if child == nil {
			child = new(Trie)
			node.children[r] = child

			node.keys = append(node.keys, r)
		}
		node = child
	}
	isNew := node.value == nil
	node.value = value
	return isNew
}

func (trie *Trie) Delete(key string) bool {
	path := make([]nodeRune, len(key)) // record ancestors to check later
	node := trie
	for i, r := range key {
		path[i] = nodeRune{r: r, node: node}
		node = node.children[r]
		if node == nil {
			// node does not exist
			return false
		}
	}
	// delete the node value
	node.value = nil
	// if leaf, remove it from its parent's children map. Repeat for ancestor
	// path.
	if node.isLeaf() {
		// iterate backwards over path
		for i := len(key) - 1; i >= 0; i-- {
			if path[i].node == nil {
				continue
			}
			parent := path[i].node
			r := path[i].r
			delete(parent.children, r)
			if !parent.isLeaf() {
				// parent has other children, stop
				break
			}
			parent.children = nil
			if parent.value != nil {
				// parent has a value, stop
				break
			}
		}
	}
	return true // node (internal or not) existed and its value was nil'd
}

// WalkFunc defines some action to take on the given key and value during
// a Trie Walk. Returning a non-nil error will terminate the Walk.
type WalkFunc func(key string, value any) error

// Walk iterates over each key/value stored in the trie and calls the given
// walker function with the key and value. If the walker function returns
// an error, the walk is aborted.
// The traversal is depth first with no guaranteed order.
func (trie *Trie) Walk(walker WalkFunc) error {
	return trie.walk("", walker)
}

// WalkLeaves iterates over each key/value of every node after the given prefix,
// calling the given walker function for each key/value.
// If the walker function returns an error, the walk is aborted.
func (trie *Trie) WalkLeaves(prefix string, walker WalkFunc) error {
	node := trie
	for _, r := range prefix {
		next, ok := node.children[r]
		if !ok || next == nil {
			return nil // not found, nothing to walk. consider stepping up the trie & retrying based on popularity
		}
		node = next
	}

	if node.value != nil {
		if err := walker(prefix, node.value); err != nil {
			return err
		}
	}

	for _, r := range node.keys {
		child := node.children[r]
		// +string() could be optimized
		if err := child.walk(prefix+string(r), walker); err != nil {
			return err
		}
	}

	return nil
}

// WalkPath iterates over each key/value in the path in trie from the root to
// the node at the given key, calling the given walker function for each
// key/value. If the walker function returns an error, the walk is aborted.
func (trie *Trie) WalkPath(key string, walker WalkFunc) error {
	// Get root value if one exists.
	if trie.value != nil {
		if err := walker("", trie.value); err != nil {
			return err
		}
	}

	for i, r := range key {
		if trie = trie.children[r]; trie == nil {
			return nil
		}
		if trie.value != nil {
			end := i + utf8.RuneLen(r)
			if err := walker(string(key[:end]), trie.value); err != nil {
				return err
			}
		}
	}
	return nil
}

type nodeRune struct {
	node *Trie
	r    rune
}

func (trie *Trie) walk(key string, walker WalkFunc) error {
	if trie.value != nil {
		if err := walker(key, trie.value); err != nil {
			return err
		}
	}

	for _, r := range trie.keys {
		child := trie.children[r]
		// +string() could be optimized
		if err := child.walk(key+string(r), walker); err != nil {
			return err
		}
	}

	return nil
}

func (trie *Trie) isLeaf() bool {
	return len(trie.children) == 0
}
