// Copyright (c) the go-tex/texmf authors.
// SPDX-License-Identifier: BSD-3-Clause

package texmf

// This file is the catalogue: the bundles this module knows how to get, each
// pinned to one upstream release and one digest.
//
// A bundle is described here and fetched onto the user's machine; none of it is
// stored in this repository or in any binary built from it. That is what keeps
// the licensing question from arising: beamer offers itself "under the LaTeX
// Project Public License and/or under the GNU Public License", and a download is
// not a redistribution, so nothing here has to choose between them on the user's
// behalf.

// beamerVersion is the pinned upstream release. Raising it means raising the
// digest in the same commit — the two are one fact.
const beamerVersion = "3.77"

// Beamer is the beamer presentation class and the files it loads.
//
// Measured over 10025 real talks: with these files present the engine renders
// 99.9% of them and ~8.7 pages per talk; without them, falling back to the
// engine's own emulation, 92.3% and ~1.4 pages. The difference is not an edge
// case, it is most of the content.
//
// The archive is beamer's TDS distribution. Only tex/latex/beamer/ is extracted:
// the rest is documentation and sources, thousands of files the engine never
// opens.
//
// Routes, in order:
//
//  1. ghcr.io/go-tex/texmf/beamer — a registry the project controls, so the
//     default route does not depend on a third party staying up;
//  2. the upstream release itself, so the bundle stays reachable when the
//     registry is not.
//
// Both must produce the same bytes: SHA256 is checked whichever route ran, so a
// route is a delivery mechanism and never a trust anchor.
var Beamer = Bundle{
	Name:     "beamer",
	Version:  beamerVersion,
	SHA256:   "2ab4acf4c6be0d96d3f18161b08fd8e56ab54d380686f6440a42705e48c76f76",
	Prefixes: []string{"tex/latex/beamer/"},
	Provides: []string{"beamer", "beamerarticle"},
	Sources: []Source{
		OCISource{
			Registry:   "ghcr.io",
			Repository: "go-tex/texmf/beamer",
			Reference:  beamerVersion,
			Label:      "ghcr.io/go-tex/texmf/beamer:" + beamerVersion,
		},
		HTTPSource{
			URL:   "https://github.com/josephwright/beamer/releases/download/v" + beamerVersion + "/beamer.tds.zip",
			Label: "upstream release josephwright/beamer v" + beamerVersion,
		},
	},
}

// translatorVersion is the pinned upstream release.
const translatorVersion = "1.12d"

// Translator is the translator package: the word-by-word translation mechanism
// beamer loads for every talk (beamerbasetranslator.sty requires it and then
// asks for six dictionaries).
//
// Without it a talk loses the words a theme puts on the slide rather than the
// author: an undefined \translate leaves its own argument's braces behind, so
// every theorem and definition was headed "{Theorem} 2." and "{Definition} 1."
// instead of the language's own word — "Théorème", "Définition" — since the
// dictionaries carry 21 languages and this corpus is full of talks that are not
// in English.
//
// The route is the tag's own source archive rather than a release asset:
// translator publishes no assets, and CTAN's install path
// (install/macros/latex/contrib/translator.tds.zip) names no version — it serves
// whatever is current, so it could not carry a pin. The archive's single prefix
// therefore carries the version, which is what a GitHub source zip unpacks into.
var Translator = Bundle{
	Name:     "translator",
	Version:  translatorVersion,
	SHA256:   "89a7be175e1f8ae1b5ea479a22a7c2c0e02f95a6fb457ac97ffd9eaf7b573eba",
	Prefixes: []string{"translator-" + translatorVersion + "/"},
	Provides: []string{"translator"},
	Sources: []Source{
		OCISource{
			Registry:   "ghcr.io",
			Repository: "go-tex/texmf/translator",
			Reference:  translatorVersion,
			Label:      "ghcr.io/go-tex/texmf/translator:" + translatorVersion,
		},
		HTTPSource{
			URL:   "https://github.com/josephwright/translator/archive/refs/tags/v" + translatorVersion + ".zip",
			Label: "upstream tag josephwright/translator v" + translatorVersion,
		},
	},
}

// pgfVersion and pgfplotsVersion are the pinned upstream releases. Raising one
// means raising its digest in the same commit — the two are one fact.
const (
	pgfVersion      = "3.1.12"
	pgfplotsVersion = "1.18.2"
)

// PGF is pgf and TikZ: the drawing package the engine emulates when it is absent
// and loads for real when it is present.
//
// Two prefixes, because pgf splits itself the way a package that serves both
// plain TeX and LaTeX has to: the .sty wrappers live under tex/latex/pgf/ and
// almost everything else — tikz.code.tex, pgfcore, pgfkeys, the pgfsys drivers —
// under tex/generic/pgf/. Loading only one half loads nothing.
//
// The .lua files under those trees are dropped on the way out (see readZip): the
// engine has no Lua interpreter, and they are the only base-name collisions pgf
// has.
var PGF = Bundle{
	Name:     "pgf",
	Version:  pgfVersion,
	SHA256:   "d243b67705ab4f0e4fe91c4b26ed9da67cd7b0643fc38f158e91b600df9ba15e",
	Prefixes: []string{"tex/generic/pgf/", "tex/latex/pgf/"},
	// Every .sty the archive ships, so a document reaches pgf by whichever of
	// its faces it names. tikz is the one that matters: it is how nearly every
	// document asks for this bundle.
	Provides: []string{
		"tikz", "pgf", "pgfcore", "pgfmath", "pgfkeys", "pgffor", "pgfpages",
		"pgfrcs", "pgfsys", "pgfparser", "pgfcalendar", "pgfpict2e", "pgfnodes",
		"pgfarrows", "pgfautomata", "pgfheaps", "pgfshade", "xxcolor",
		"tikzexternal", "pgfmanual",
		"pgfbaseimage", "pgfbaselayers", "pgfbasematrix", "pgfbasepatterns",
		"pgfbaseplot", "pgfbaseshapes", "pgfbasesnakes",
		"pgflibraryarrows", "pgflibraryautomata", "pgflibraryplothandlers",
		"pgflibraryplotmarks", "pgflibraryshapes", "pgflibrarysnakes",
		"pgflibrarytikzbackgrounds", "pgflibrarytikztrees",
		"pgfcomp-version-0-65", "pgfcomp-version-1-18",
	},
	Sources: []Source{
		OCISource{
			Registry:   "ghcr.io",
			Repository: "go-tex/texmf/pgf",
			Reference:  pgfVersion,
			Label:      "ghcr.io/go-tex/texmf/pgf:" + pgfVersion,
		},
		HTTPSource{
			URL:   "https://github.com/pgf-tikz/pgf/releases/download/" + pgfVersion + "/pgf_" + pgfVersion + ".tds.zip",
			Label: "upstream release pgf-tikz/pgf " + pgfVersion,
		},
	},
}

// PGFPlots is pgfplots, which draws function plots on top of pgf and cannot load
// without it.
//
// It is the single largest thing standing between the engine and a real paper's
// figures: of the arXiv documents that contain a tikzpicture and draw nothing,
// more than half use pgfplots, and \addplot is by a wide margin the most common
// command the engine reports as undefined.
var PGFPlots = Bundle{
	Name:     "pgfplots",
	Version:  pgfplotsVersion,
	SHA256:   "4c4f33e976ba01d3f635c92d0a697a70c2c8779d5bcaae3b3ec2fbd8c82cc7ce",
	Prefixes: []string{"tex/generic/pgfplots/", "tex/latex/pgfplots/"},
	// The archive ships six .sty files; the other four — a regression test, a
	// bug-report template, an old-pgf shim and an assertion module — are
	// internal and no document loads them by name.
	Provides: []string{"pgfplots", "pgfplotstable"},
	Sources: []Source{
		OCISource{
			Registry:   "ghcr.io",
			Repository: "go-tex/texmf/pgfplots",
			Reference:  pgfplotsVersion,
			Label:      "ghcr.io/go-tex/texmf/pgfplots:" + pgfplotsVersion,
		},
		HTTPSource{
			URL:   "https://github.com/pgf-tikz/pgfplots/releases/download/" + pgfplotsVersion + "/pgfplots_" + pgfplotsVersion + ".tds.zip",
			Label: "upstream release pgf-tikz/pgfplots " + pgfplotsVersion,
		},
	},
}

// natbibVersion is the pinned release, and it is a TeX Live package REVISION
// rather than CTAN's "8.31b". That is deliberate and it is what the archive
// itself says: the pinned file carries tlpkg/tlpobj/natbib.tlpobj with
// "revision 79618", and the revision is what changes when the shipped bytes
// change — CTAN's 8.31b has named the same package since 2010. Raising it means
// raising the digest and the URL in the same commit; the three are one fact.
const natbibVersion = "r79618"

// natbibCTANVersion is what CTAN calls the package, recorded so nobody has to
// wonder whether r79618 is a different natbib. It is not used in a URL.
const natbibCTANVersion = "8.31b"

// Natbib is natbib: author-year and numbered citations, and the package a
// quarter of real papers load for them.
//
// Without it an engine's own emulation renders \citep{alpha} as "[1]" where a
// reference build gives "(Author et al., 2021)" — a citation about three times
// too narrow, on 68 of 154 measured arXiv papers, 20 of which load natbib by
// name (go-tex/engine#703). With the real package the output matches the
// reference word for word, so this is a delivery problem and not a typesetting
// one.
//
// ⛔ THE ARCHIVE IS TeX LIVE'S, AND THAT IS NOT A PREFERENCE. natbib ships on
// CTAN as natbib.dtx + natbib.ins and NOTHING ELSE: there is no TDS zip
// (install/macros/latex/contrib/natbib.tds.zip is a 404) and natbib.zip holds
// the sources, the three .bst and two PDFs, with no generated .sty anywhere. A
// ready natbib.sty exists only where docstrip has already been run, which is
// inside a distribution. TeX Live's runtime package is exactly the files an
// engine wants and is .tar.xz, which is why this module reads one (tarxz.go).
//
// The route names the REVISION — archive/natbib.r79618.tar.xz — and not
// archive/natbib.tar.xz, which serves whatever is current and so could not
// carry a pin. Measured 2026-11-15: the revisioned file and the unversioned one
// are byte-identical (both sha256 212c77a3…), so this URL costs nothing and
// says what it serves.
//
// ⚠ The frozen snapshot historic/systems/texlive/2025/tlnet-final/archive/
// natbib.tar.xz holds the same five files and the same bytes INSIDE (natbib.sty
// is d9b0f6ed58f5c260d2df9435b97da23ca326e3596db8ef0681bbff7a14343603 from
// either) but is a different .tar.xz: two independently compressed tarballs are
// not the same file. It is the fallback to reach for if tlnet ever prunes this
// revision, and it would need its own digest — which is exactly why a pin names
// ONE archive and TestUpstreamPinsStillHold exists to notice when it moves.
var Natbib = Bundle{
	Name:     "natbib",
	Version:  natbibVersion,
	SHA256:   "212c77a30dab80de50ffb64a497ab491ed1ff3439e76811993c19428faa1927a",
	Prefixes: []string{"tex/latex/natbib/"},
	// The archive ships natbib.sty and bibentry.sty under that prefix, plus the
	// three .bst under bibtex/bst/natbib/ — which no \usepackage names, and which
	// an engine that does not run BibTeX never opens.
	Provides: []string{"natbib", "bibentry"},
	Sources: []Source{
		OCISource{
			Registry:   "ghcr.io",
			Repository: "go-tex/texmf/natbib",
			Reference:  natbibVersion,
			Label:      "ghcr.io/go-tex/texmf/natbib:" + natbibVersion,
		},
		HTTPSource{
			URL:   "https://mirror.ctan.org/systems/texlive/tlnet/archive/natbib." + natbibVersion + ".tar.xz",
			Label: "TeX Live tlnet, natbib " + natbibVersion + " (CTAN " + natbibCTANVersion + ")",
		},
	},
}

// placeinsVersion is the pinned release, a TeX Live package REVISION for the
// reason natbibVersion is. Raising it means raising the digest and the URL in
// the same commit.
const placeinsVersion = "r77682"

// placeinsCTANVersion is what CTAN calls the package; it is not used in a URL.
const placeinsCTANVersion = "2.2"

// Placeins is placeins: \FloatBarrier, and its [section] option, which keep
// floats from drifting past a point in the document.
//
// Without it \FloatBarrier is undefined, so a paper's floats are placed as if
// its author had never written the barrier and pages break elsewhere
// (go-tex/engine#1072: 12 papers of a 154-paper arXiv corpus load the package).
//
// TeX Live's runtime package is the one file an engine wants, placeins.sty,
// public domain (tlpobj "catalogue-license pd", revision 77682, read
// 2026-12-24).
var Placeins = Bundle{
	Name:     "placeins",
	Version:  placeinsVersion,
	SHA256:   "ebb7331c8c769993ff30281b3f4d97267ec7cb2efca0388816ac7f3d929aeaec",
	Prefixes: []string{"tex/latex/placeins/"},
	Provides: []string{"placeins"},
	Sources: []Source{
		OCISource{
			Registry:   "ghcr.io",
			Repository: "go-tex/texmf/placeins",
			Reference:  placeinsVersion,
			Label:      "ghcr.io/go-tex/texmf/placeins:" + placeinsVersion,
		},
		HTTPSource{
			URL:   "https://mirror.ctan.org/systems/texlive/tlnet/archive/placeins." + placeinsVersion + ".tar.xz",
			Label: "TeX Live tlnet, placeins " + placeinsVersion + " (CTAN " + placeinsCTANVersion + ")",
		},
	},
}

// Requires names the bundles a bundle cannot load without, innermost first. It is
// a fact about the packages, not about any one caller, so it belongs beside the
// pins rather than in whatever program happens to fetch them.
var Requires = map[string][]string{
	PGFPlots.Name: {PGF.Name},
	Beamer.Name:   {Translator.Name},
}

// WithDependencies returns b preceded by everything it requires, in load order
// and without repeats.
func WithDependencies(b Bundle) []Bundle {
	var out []Bundle
	seen := map[string]bool{}
	var add func(Bundle)
	add = func(x Bundle) {
		if seen[x.Name] {
			return
		}
		seen[x.Name] = true
		for _, dep := range Requires[x.Name] {
			if d, ok := Lookup(dep); ok {
				add(d)
			}
		}
		out = append(out, x)
	}
	add(b)
	return out
}

// inconsolataVersion is the pinned release, a TeX Live package REVISION for the
// reason natbibVersion is: the pinned archive carries tlpkg/tlpobj/inconsolata.tlpobj
// saying "revision 79618", and CTAN's "1.121" names the package across revisions.
// Raising it means raising the digest and the URL in the same commit.
const inconsolataVersion = "r79618"

// inconsolataCTANVersion is what CTAN calls the package; it is not used in a URL.
const inconsolataCTANVersion = "1.121"

// Inconsolata is the monospaced face \usepackage{zi4} and \usepackage{inconsolata}
// ask for: Inconsolatazi4-Regular.otf and Inconsolatazi4-Bold.otf.
//
// acmart loads it by name (\RequirePackage[varqu]{zi4}), so every paper in that
// class sets \texttt in it under any reference build, where an engine with no such
// font sets Latin Modern Mono — a different advance, so different line breaks in
// every verbatim and \texttt run.
//
// Provenance, read from the archive and the TeX Live database on 2026-11-22:
//
//   - the archive is TeX Live's runtime package inconsolata.r79618.tar.xz, sha256
//     d3d9d4c4…af06e. CTAN ships /fonts/inconsolata as a TDS tree too, but TeX Live's
//     is the revisioned file a pin can name, as for natbib.
//   - the fonts are Raph Levien's Inconsolata, SIL Open Font License 1.1 (the
//     package's doc/fonts/inconsolata/OFL.txt). tlpkg/tlpobj/inconsolata.tlpobj
//     lists "catalogue-license ofl apache2 lppl1.3": the OFL covers the faces, the
//     other two the .sty/.fd support files, which this entry does NOT take.
//
// Only fonts/opentype/public/inconsolata/ is taken, and of its four files this
// engine opens the two zi4 ones; InconsolataN-* belong to the nonzero-slashed
// variant and ride along because a prefix is a directory, not a list.
var Inconsolata = Bundle{
	Name:     "inconsolata",
	Version:  inconsolataVersion,
	SHA256:   "d3d9d4c42f421588a8f50f34e4aa8d482ec684d8baed536c27b7b3604a7af06e",
	Prefixes: []string{"fonts/opentype/public/inconsolata/"},
	Provides: []string{"inconsolata", "zi4"},
	Sources: []Source{
		OCISource{
			Registry:   "ghcr.io",
			Repository: "go-tex/texmf/inconsolata",
			Reference:  inconsolataVersion,
			Label:      "ghcr.io/go-tex/texmf/inconsolata:" + inconsolataVersion,
		},
		HTTPSource{
			URL:   "https://mirror.ctan.org/systems/texlive/tlnet/archive/inconsolata." + inconsolataVersion + ".tar.xz",
			Label: "TeX Live tlnet, inconsolata " + inconsolataVersion + " (CTAN " + inconsolataCTANVersion + ")",
		},
	},
}

// All is the catalogue, keyed by bundle name. The publish workflow reads a pin
// from here rather than repeating it in YAML, so a mirror can never carry a
// version or digest this code does not name.
var All = map[string]Bundle{
	Beamer.Name:     Beamer,
	Natbib.Name:     Natbib,
	Placeins.Name:   Placeins,
	PGF.Name:        PGF,
	PGFPlots.Name:   PGFPlots,
	Translator.Name: Translator,

	LinuxLibertine.Name: LinuxLibertine,
	Libertinus.Name:     Libertinus,
	Inconsolata.Name:    Inconsolata,
}

// Lookup returns the catalogue bundle that answers a name — its own, or one of
// the package names it Provides. Matching only the bundle name would mean
// \usepackage{tikz} reaches nothing, since no archive is called tikz.
func Lookup(name string) (Bundle, bool) {
	if b, ok := All[name]; ok {
		return b, true
	}
	for _, b := range All {
		for _, p := range b.Provides {
			if p == name {
				return b, true
			}
		}
	}
	return Bundle{}, false
}

// UpstreamURL returns the bundle's upstream route, which is by convention its
// last one: the registry mirrors exist to be tried first, and the publisher
// needs the source they mirror.
func UpstreamURL(b Bundle) (string, bool) {
	for i := len(b.Sources) - 1; i >= 0; i-- {
		if h, ok := b.Sources[i].(HTTPSource); ok {
			return h.URL, true
		}
	}
	return "", false
}

// ── text fonts ──────────────────────────────────────────────────────────────
//
// A font bundle is here for the same reason a macro bundle is: without it the
// engine sets the document in a face its author did not ask for, and WIDTH
// decides how many words fit on a line, hence how long the document is.
//
// Measured on a controlled two-column acmart document — same text, same 9pt,
// same block, same leading, and 57 lines per column in both engines — the
// engine's built-in face set 4.619bp per character against Linux Libertine's
// 3.990: 15.8% wider, 8.77 words to a line instead of 10.04, two extra pages out
// of eight (go-tex/engine#310). With the font present the engine measures 4.584
// against tectonic's 4.582.
//
// Only faces a reference build honours are worth fetching. Asked what it embeds
// for each package, tectonic answers Latin Modern for times, mathptmx, txfonts
// and helvet — the old PSNFSS packages name a Type1 family its XeTeX path does
// not resolve — and the real face only for newtxtext, libertine and libertinus.

// linuxLibertineVersion is the pinned upstream release. Raising it means raising
// the digest in the same commit — the two are one fact.
const linuxLibertineVersion = "5.3.0"

// LinuxLibertine is the Linux Libertine and Linux Biolinum families in OpenType.
//
// acmart asks for them by name (\RequirePackage{libertine}), so every paper in
// that class — the largest single family in the fidelity corpus — is set in
// Libertine by any reference build and was not set in it here.
//
// The archive is the upstream OpenType release, a gzipped tar rather than a zip:
// Linux Libertine publishes LinLibertineOTF_<version>_<date>.tgz and nothing
// else. Its files sit at the archive ROOT, so the prefixes are the font-name
// stems rather than a directory — which is also what keeps the licences and
// changelogs beside them out of the tree.
var LinuxLibertine = Bundle{
	Name:     "linuxlibertine",
	Version:  linuxLibertineVersion,
	SHA256:   "3eb84d13e59d390a3f0b15f93bbb590de693dd5f29c4e8083317dbbadf6fb985",
	Prefixes: []string{"LinLibertine_", "LinBiolinum_"},
	Provides: []string{"libertine", "biolinum"},
	Sources: []Source{
		OCISource{
			Registry:   "ghcr.io",
			Repository: "go-tex/texmf/linuxlibertine",
			Reference:  linuxLibertineVersion,
			Label:      "ghcr.io/go-tex/texmf/linuxlibertine:" + linuxLibertineVersion,
		},
		HTTPSource{
			URL: "https://downloads.sourceforge.net/project/linuxlibertine/linuxlibertine/" +
				linuxLibertineVersion + "/LinLibertineOTF_" + linuxLibertineVersion + "_2012_07_02.tgz",
			Label: "upstream release linuxlibertine " + linuxLibertineVersion,
		},
	},
}

// libertinusVersion is the pinned upstream release.
const libertinusVersion = "7.051"

// Libertinus is the Libertinus family, Linux Libertine's maintained successor
// and what \usepackage{libertinus} asks for.
//
// Only static/OTF/ is taken: the release also carries variable fonts, web
// formats, sources and documentation, none of which this engine opens.
var Libertinus = Bundle{
	Name:     "libertinus",
	Version:  libertinusVersion,
	SHA256:   "4d9be29b5cb380c35af8ba967abcc752ad1e07be1f738a9789c33e0dd7478c92",
	Prefixes: []string{"Libertinus-" + libertinusVersion + "/static/OTF/"},
	Provides: []string{"libertinus"},
	Sources: []Source{
		OCISource{
			Registry:   "ghcr.io",
			Repository: "go-tex/texmf/libertinus",
			Reference:  libertinusVersion,
			Label:      "ghcr.io/go-tex/texmf/libertinus:" + libertinusVersion,
		},
		HTTPSource{
			URL: "https://github.com/alerque/libertinus/releases/download/v" + libertinusVersion +
				"/Libertinus-" + libertinusVersion + ".zip",
			Label: "upstream release alerque/libertinus v" + libertinusVersion,
		},
	},
}
