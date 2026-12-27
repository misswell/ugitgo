package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
)

// Workers return translation keys. Only the UI thread may read currentLanguage.
type professionalCreationProblem string

func (e professionalCreationProblem) Error() string { return string(e) }

// A typed complete path still works without a name. A directory selected
// in the picker must not become a repository accidentally when the name is empty.
func professionalCreationTarget(raw, name string, inPlace bool, picked string) (string, bool) {
	raw, name = strings.TrimSpace(raw), strings.TrimSpace(name)
	if raw == "" {
		return "", false
	}
	if inPlace {
		return raw, true
	}
	if name == "" {
		return raw, picked == "" || filepath.Clean(raw) != filepath.Clean(picked)
	}
	if name == "." || strings.EqualFold(name, ".git") || !filepath.IsLocal(name) || strings.ContainsAny(name, "/\\:\x00\r\n") {
		return "", false
	}
	return filepath.Join(raw, name), true
}

func (home *professionalHomeState) chooseEngine(engine string) {
	previous := home.newEngine.Peek()
	home.newEngine.Set(engine)
	if engine == "Other" {
		engine = ""
	}
	if engine != "" || home.newLFS.Peek() == previous {
		home.newLFS.Set(engine)
	}
	if engine != "" || home.newIgnore.Peek() == previous {
		home.newIgnore.Set(engine)
	}
	home.newError.Set("")
}

func (home *professionalHomeState) chooseInPlace(enabled bool) {
	home.newInit.Set(enabled)
	if enabled {
		home.newReadme.Set(false)
	}
	home.newError.Set("")
}

func professionalCreationFiles(readme bool, ignore, lfs string) (map[string]string, error) {
	files, err := professionalInitialFiles(readme, ignore)
	if err != nil || lfs == "" {
		return files, err
	}
	rules, ok := professionalLFSRules(lfs)
	if !ok {
		return nil, fmt.Errorf("unknown Git LFS profile")
	}
	files[".gitattributes"] = rules
	return files, nil
}

// Only binary formats. Leave engine metadata, YAML scenes and source text
// available to Git's normal text diff and merge.
func professionalLFSRules(profile string) (string, bool) {
	extensions := "psd tif tiff wav mp4 mov zip"
	switch profile {
	case "Common":
	case "Unity":
		extensions += " fbx blend unitypackage exr"
	case "UnrealEngine":
		extensions += " uasset umap ubulk uexp"
	default:
		return "", false
	}
	var rules strings.Builder
	for _, ext := range strings.Fields(extensions) {
		fmt.Fprintf(&rules, "*.%s filter=lfs diff=lfs merge=lfs -text\n", ext)
	}
	return rules.String(), true
}

func (a *app) browseProfessionalNew(home *professionalHomeState) {
	home.openBrowseSeq++
	sequence, generation, original := home.openBrowseSeq, a.generation, home.newPath.Peek()
	initial := original
	if _, remote := canonicalRemoteReference(initial); remote {
		initial = ""
	}
	options := mygo.OpenDialogOptions{Parent: a.window, Title: tr("Local repository path"), DefaultPath: initial, ButtonLabel: tr("Choose folder"), Directory: true, CreateDirectories: true}
	go func() {
		defer a.recoverBackground()
		paths, err := chooseRepositoryFolder(options)
		a.update(func() {
			if sequence != home.openBrowseSeq || generation != a.generation || original != home.newPath.Peek() || !home.managerOpen.Peek() || home.managerSection.Peek() != professionalManagerNew || home.newTab.Peek() != professionalNewRepository {
				return
			}
			if err != nil {
				home.newError.Set(safeError(err))
				return
			}
			if len(paths) > 0 {
				home.newPicked = paths[0]
				home.newPath.Set(paths[0])
				home.newError.Set("")
			}
		})
	}()
}

// Use the project MIT template only after the user selects it and supplies
// their own holder. Do not infer an identity from Git or the signed-in account.
func professionalLicenseText(license, holder string) (string, bool) {
	holder = strings.TrimSpace(holder)
	if license != "MIT" || holder == "" || strings.ContainsAny(holder, "\x00\r\n") {
		return "", false
	}
	return fmt.Sprintf(`MIT License

Copyright (c) %d %s

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
`, time.Now().Year(), holder), true
}
