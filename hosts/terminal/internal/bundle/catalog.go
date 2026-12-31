package bundle

import (
	"fmt"
	"slices"
	"strings"
)

// Archive names are indexed by their complete member path. No output path is
// ever taken from the network. A source build runs only after hash validation.
type archive struct {
	url, digest string
	files       map[string]string
	build       string
}

type plan []archive

const (
	releases = "https://github.com/Helms-AI/"
	sources  = "https://codeload.github.com/Helms-AI/"
	market   = "ec08f1b2ed058d73a932fe23d0d35185e57749e9"
)

func platformPlan(platform string, macMajor int) (plan, error) {
	var target, digest string
	switch platform {
	case "darwin/arm64":
		if macMajor < 15 {
			return nil, fmt.Errorf("Ferro requires macOS 15 or later on Apple Silicon")
		}
		target, digest = "macos-arm64", "1148d8b53d7f8293751d8075e4b73779b06f0d348aead6aa9ab3b7265e86432b"
	case "linux/arm64":
		target, digest = "linux-aarch64", "6bdbbc80a36f12b16a03c55fadf0a76ea901c5bc40707fd2109f40a3b8c922a3"
	case "linux/amd64":
		target, digest = "linux-x86_64", "bacc30f01332e8c6850fe4820cf4a10a152af5db64c56c56de42692cc4ad9913"
	default:
		return nil, fmt.Errorf("no bundled Ferro release for %s", platform)
	}
	p := plan{{
		url:    releases + "ferro/releases/download/v0.3.0/ferro-v0.3.0-" + target + ".tar.gz",
		digest: digest, files: map[string]string{"ferro": "ferro"},
	}}
	if platform != "linux/amd64" {
		const prefix = "ferro-marketplace-" + market + "/plugins/"
		files := map[string]string{prefix + "ferro-desktop/runtime/ferro-desktop-" + target: "ferro-desktop"}
		if platform == "darwin/arm64" {
			for plugin, exe := range map[string]string{
				"ferro-memories": "ferro-memories", "ferro-capture": "ferro-capture",
				"ferro-designer": "ferro-designer", "ferro-disk": "ferrodisk-mcp",
			} {
				files[prefix+plugin+"/runtime/"+exe+"-"+target] = exe
			}
			if macMajor >= 27 {
				files[prefix+"ferro-acp/runtime/ferro-acp-macos-arm64"] = "ferro-acp"
				files[prefix+"ferro-harness-detection/runtime/ferro-harness-detect-macos-arm64"] = "ferro-harness-detect"
			}
			files[prefix+"ferro-designer/runtime/ferro-designer-core-macos-arm64"] = "ferro-designer-core"
		}
		p = append(p, archive{
			url:    sources + "ferro-marketplace/tar.gz/" + market,
			digest: "5c108715cc1a1f8c2bd1e22c5e854e89a30e5416a7a6bc1adf0ee8813f6c5f48", files: files,
		})
	}
	if platform == "darwin/arm64" {
		// These three prebuilt tools target macOS 27. Earlier hosts compile
		// the same versions using the bundled compiler and local clang.
		if macMajor < 27 {
			return append(p, sourceTools()...), nil
		}
		return append(p, archive{
			url:    releases + "ferro-plugger/releases/download/v0.5.0/ferro-architect-v0.5.0-macos-arm64.tar.gz",
			digest: "54aaab5b24a80b71a2c2b8b902a9c0a6039e9e0d1bebd67948e882cc1e7ed05a",
			files:  map[string]string{"ferro-architect": "ferro-architect"},
		}), nil
	}
	p = append(p, sourceTools()...)
	return append(p, linuxTools()...), nil
}

func sourceTools() plan {
	return plan{
		buildSource("ferro-acp", "396a5f7bdb518d57ced516962df0c43b58a13b2f",
			"d8d3da43272c61f49a363f29f5c3c15c64046981930e52298571769c4c4c01ff",
			"ferro-acp", "framing.ferro main.ferro protocol.ferro tck.ferro transport.ferro"),
		buildSource("ferro-harness-detection", "43dd4830d541425a46b20e79cb997956065a51fa",
			"54cfd718c04238fc108eb80eb5af2fcfea269c2d39eeac5f7930b73d1a938177",
			"ferro-harness-detect", "catalog.ferro discovery.ferro main.ferro model.ferro tck.ferro"),
		buildSource("ferro-plugger", "bd26c213a4525bcb5edc41a31baf311a8499a471",
			"d31133dcc29b540c66286f63a877938cde03202cc67c250461cada23f29770c5",
			"ferro-architect",
			"architect/architect.lock architect/atomic_audit.ferro architect/commands.ferro "+
				"architect/governance.ferro architect/main.ferro architect/mcp.ferro architect/templates.ferro "+
				"plugger/model.ferro plugger/lockfile.ferro plugger/lockfile_io.ferro plugger/contracts/shell.ferro "+
				"plugger/pipeline.ferro plugger/decorators.ferro plugger/container.ferro plugger/tck.ferro"),
	}
}

func linuxTools() plan {
	// Both Linux hosts use the same platform-independent Python CLI files.
	const capture = "ferro-capture-0.2.1-linux-x86_64/share/ferro-capture/"
	const memoryRef = "3d484512020d931d2dbba1a3e12fd723d53ad305"
	const memories = "ferro-memories-" + memoryRef + "/hosts/linux-gtk4-wayland/"
	return plan{
		{url: releases + "ferro-capture/releases/download/v0.2.1/ferro-capture-0.2.1-linux-x86_64.tar.gz",
			digest: "b2e8abc16461c07a2cef10bfecac2909b5099948cc4845544e2e3ba376ece924",
			files: pythonFiles(capture, "ferro_capture_cli.py", "ferro-capture",
				"ferro_capture_gtk4.py ferro_capture_state.py hotkeys_and_tray.py storage_providers.py")},
		{url: sources + "ferro-memories/tar.gz/" + memoryRef,
			digest: "7772c24e65239767bcd60ece9485a5569f013915d9a3225f498760979e3eafed",
			files: pythonFiles(memories, "ferro_memories_cli.py", "ferro-memories",
				"inotify_watcher.py sqlite_brain_store.py synapse_transports.py")},
	}
}

func pythonFiles(prefix, entry, exe, deps string) map[string]string {
	files := map[string]string{prefix + entry: exe}
	for _, name := range strings.Fields(deps) {
		files[prefix+name] = name
	}
	return files
}

func buildSource(repo, ref, digest, exe, names string) archive {
	files := make(map[string]string)
	for _, name := range strings.Fields(names) {
		files[repo+"-"+ref+"/src/"+name] = "src/" + name
	}
	return archive{url: sources + repo + "/tar.gz/" + ref, digest: digest, files: files, build: exe}
}

func (p plan) outputs() []string {
	var files []string
	for _, a := range p {
		if a.build != "" {
			files = append(files, a.build)
			continue
		}
		for _, name := range a.files {
			files = append(files, name)
		}
	}
	slices.Sort(files)
	return files
}

func (p plan) report() Report {
	out := p.outputs()
	r := Report{Installed: []string{}, Unsupported: []string{}}
	for _, exe := range []string{"ferro", "ferro-acp", "ferro-architect", "ferro-capture", "ferro-designer", "ferro-desktop", "ferro-harness-detect", "ferro-memories", "ferrodisk-mcp"} {
		if slices.Contains(out, exe) {
			r.Installed = append(r.Installed, exe)
		} else {
			r.Unsupported = append(r.Unsupported, exe)
		}
	}
	return r
}
