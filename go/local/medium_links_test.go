// SPDX-License-Identifier: EUPL-1.2

package local

import (
	"syscall"

	core "github.com/dappcore/go"
)

// A model folder whose files are absolute symlinks into a cache (how
// go-inference and Hugging Face lay them out): a whole-filesystem medium
// reads through them, and deleting a link leaves what it points at.
func TestLocal_WholeFilesystem_AbsoluteSymlinks_Good(t *core.T) {
	cache, models := t.TempDir(), t.TempDir()
	blob := core.Path(cache, "blob")
	core.RequireTrue(t, core.WriteFile(blob, []byte(`{"arch":"gemma4"}`), 0600).OK)
	core.RequireTrue(t, core.MkdirAll(core.Path(cache, "snapshot"), 0700).OK)
	core.RequireTrue(t, core.WriteFile(core.Path(cache, "snapshot", "tokenizer.json"), []byte("{}"), 0600).OK)

	model := core.Path(models, "e2b")
	core.RequireTrue(t, core.MkdirAll(model, 0700).OK)
	if err := syscall.Symlink(blob, core.Path(model, "config.json")); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	core.RequireNoError(t, syscall.Symlink(core.Path(cache, "snapshot"), core.Path(models, "linked")))

	medium, err := New("/")
	core.RequireNoError(t, err)
	t.Cleanup(func() { core.AssertNoError(t, medium.Close()) })

	got, err := medium.Read(core.Path(model, "config.json"))
	core.RequireNoError(t, err)
	core.AssertEqual(t, `{"arch":"gemma4"}`, got)
	core.AssertTrue(t, medium.IsFile(core.Path(model, "config.json")))
	got, err = medium.Read(core.Path(models, "linked", "tokenizer.json"))
	core.RequireNoError(t, err)
	core.AssertEqual(t, "{}", got)
	core.RequireNoError(t, medium.Write(core.Path(models, "linked", "new", "file.txt"), "made"))
	core.AssertTrue(t, core.Stat(core.Path(cache, "snapshot", "new", "file.txt")).OK)

	core.RequireNoError(t, medium.Delete(core.Path(model, "config.json")))
	core.AssertTrue(t, core.Stat(blob).OK, "deleting the link deleted the file it pointed at")
	core.AssertFalse(t, core.Lstat(core.Path(model, "config.json")).OK)
}

// A medium rooted in a folder still refuses an absolute link out of it.
func TestLocal_Sandboxed_AbsoluteSymlink_Bad(t *core.T) {
	outside, root := t.TempDir(), t.TempDir()
	secret := core.Path(outside, "secret.txt")
	core.RequireTrue(t, core.WriteFile(secret, []byte("outside"), 0600).OK)
	if err := syscall.Symlink(secret, core.Path(root, "link.txt")); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	medium, err := New(root)
	core.RequireNoError(t, err)
	t.Cleanup(func() { core.AssertNoError(t, medium.Close()) })
	_, err = medium.Read("link.txt")
	core.AssertError(t, err)
}

func TestLocal_ResolveLinks_Ugly(t *core.T) {
	dir := t.TempDir()
	resolved := core.PathEvalSymlinks(dir)
	core.RequireTrue(t, resolved.OK)
	real := resolved.Value.(string)
	// Folders that aren't there yet keep their names under the real parent.
	core.AssertEqual(t, core.Path(real, "a", "b", "c.txt"), resolveLinks(core.Path(dir, "a", "b", "c.txt"), true))
	core.AssertEqual(t, core.Path(real, "c.txt"), resolveLinks(core.Path(dir, "c.txt"), false))
	core.AssertEqual(t, "", resolveLinks("", true))
}
