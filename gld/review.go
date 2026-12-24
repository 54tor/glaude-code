package main

// Revue des changements d'une session : ce que git voit de changé dans un dépôt de la session, par rapport à une base.

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	reviewBaseHead     = "head"
	reviewBaseUpstream = "upstream"
	reviewBaseCommit   = "commit"
	reviewCommitsMax   = 30
	reviewUntracked    = "?"
	reviewDiffLinesMax = 2000
	reviewDiffBytesMax = 4 << 20
	gitBinaryMarker    = "Binary files "
)

var (
	errReviewBaseUnavailable = terr("srv.review.baseIndisponible")
	reviewHashRe             = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
)

type ReviewFile struct {
	Path    string `json:"path"`
	Status  string `json:"status"`
	From    string `json:"from,omitempty"` // ancien nom d'un fichier renommé
	Touched bool   `json:"touched"`
}

type ReviewBase struct {
	Kind   string
	Commit string
}

// reviewGitHardening : un dépôt de session ne nous appartient pas forcément ; ses commandes de configuration (surveillance
// de fichiers, pilotes de diff, conversions de texte) ne doivent pas s'exécuter pendant une simple lecture.
var (
	reviewGitHardening  = []string{"--no-optional-locks", "-c", "core.fsmonitor=false"}
	reviewDiffHardening = []string{"diff", "--no-color", "--no-ext-diff", "--no-textconv"}
)

func reviewGit(repo string, args ...string) (string, error) {
	return gitOut1(repo, append(slices.Clone(reviewGitHardening), args...)...)
}

// reviewCommits : les derniers commits de la branche, parmi lesquels on choisit une base.
func reviewCommits(repo string) []UnpushedCommit {
	logOutput, err := reviewGit(repo, "log", "-n", strconv.Itoa(reviewCommitsMax), "--format=%h"+logFieldSeparator+"%s"+logFieldSeparator+"%cI")
	if err != nil {
		return []UnpushedCommit{}
	}
	return parseUnpushedLog(logOutput)
}

// reviewRef : la référence git à laquelle comparer l'arbre de travail. Un hash n'est accepté que s'il vient de reviewCommits.
func reviewRef(repo string, base ReviewBase) (string, error) {
	switch base.Kind {
	case reviewBaseHead:
		if _, err := reviewGit(repo, "rev-parse", "--verify", "-q", "HEAD"); err != nil {
			// Dépôt sans commit : tout se compare à l'arbre vide.
			return reviewGit(repo, "hash-object", "-t", "tree", "/dev/null")
		}
		return "HEAD", nil
	case reviewBaseUpstream:
		if upstream, _ := reviewGit(repo, "rev-parse", "--abbrev-ref", "@{u}"); upstream == "" {
			return "", errReviewBaseUnavailable
		}
		return "@{u}", nil
	case reviewBaseCommit:
		isProposed := slices.ContainsFunc(reviewCommits(repo), func(commit UnpushedCommit) bool { return commit.Hash == base.Commit })
		if !reviewHashRe.MatchString(base.Commit) || !isProposed {
			return "", errReviewBaseUnavailable
		}
		return base.Commit, nil
	}
	return "", errReviewBaseUnavailable
}

// parseNameStatus lit `git diff --name-status -z` : état puis chemin, séparés par NUL ; un renommage porte deux chemins.
func parseNameStatus(output string) []ReviewFile {
	var files []ReviewFile
	fields := strings.Split(output, "\x00")
	for fieldIndex := 0; fieldIndex+1 < len(fields); fieldIndex += 2 {
		status := fields[fieldIndex]
		if status == "" {
			break
		}
		file := ReviewFile{Status: status[:1], Path: fields[fieldIndex+1]}
		isRename := file.Status == "R" || file.Status == "C"
		if isRename && fieldIndex+2 < len(fields) {
			file.From, file.Path = fields[fieldIndex+1], fields[fieldIndex+2]
			fieldIndex++
		}
		files = append(files, file)
	}
	return files
}

// reviewFiles : les fichiers du dépôt qui diffèrent de la base, non suivis compris, chemins relatifs à repo.
func reviewFiles(repo string, base ReviewBase) (files []ReviewFile, more int, err error) {
	ref, err := reviewRef(repo, base)
	if err != nil {
		return nil, 0, err
	}
	changedOutput, err := reviewGit(repo, append(slices.Clone(reviewDiffHardening), "--name-status", "-z", "-M", "--relative", ref, "--")...)
	if err != nil {
		return nil, 0, err
	}
	files = parseNameStatus(changedOutput)
	untrackedOutput, _ := reviewGit(repo, "ls-files", "--others", "--exclude-standard", "-z")
	for _, untrackedPath := range strings.Split(untrackedOutput, "\x00") {
		if untrackedPath != "" {
			files = append(files, ReviewFile{Path: untrackedPath, Status: reviewUntracked})
		}
	}
	sort.SliceStable(files, func(left, right int) bool { return files[left].Path < files[right].Path })
	if more = len(files) - maxChanges; more > 0 {
		files = files[:maxChanges]
	}
	return files, max(more, 0), nil
}

type ReviewDiff struct {
	Diff      string `json:"diff"`
	Binary    bool   `json:"binary"`
	Truncated bool   `json:"truncated"`
}

// gitOutCapped : la sortie d'une commande git, coupée à limit octets (un fichier non suivi peut peser des gigaoctets).
// Le code de sortie 1 de `git diff` (« il y a des différences ») n'est pas une erreur.
func gitOutCapped(dir string, limit int64, args ...string) (output string, isCapped bool, err error) {
	commandContext, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(commandContext, "git", append([]string{"-C", dir}, args...)...) // #nosec G204 G702 -- exécutable fixe, arguments en tableau, sans shell
	cmd.Env = environNoAuth()
	applyRunAs(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", false, err
	}
	if err := cmd.Start(); err != nil {
		return "", false, err
	}
	content, _ := io.ReadAll(io.LimitReader(stdout, limit+1))
	if isCapped = int64(len(content)) > limit; isCapped {
		content = content[:limit]
		cancel()
	}
	waitErr := cmd.Wait()
	var exitErr *exec.ExitError
	hasDifferences := errors.As(waitErr, &exitErr) && exitErr.ExitCode() == 1
	if waitErr != nil && !isCapped && !hasDifferences {
		return "", false, waitErr
	}
	return strings.TrimRight(string(content), "\n"), isCapped, nil
}

// reviewFileDiff : le diff unifié d'un fichier de la liste. Un chemin qui n'en fait pas partie n'atteint jamais git.
func reviewFileDiff(repo string, base ReviewBase, path string) (ReviewDiff, error) {
	files, _, err := reviewFiles(repo, base)
	if err != nil {
		return ReviewDiff{}, err
	}
	fileIndex := slices.IndexFunc(files, func(file ReviewFile) bool { return file.Path == path })
	if fileIndex < 0 {
		return ReviewDiff{}, terr("srv.http_util.requeteInvalide")
	}
	file := files[fileIndex]
	diffArgs := append(slices.Concat(reviewGitHardening, reviewDiffHardening), "--no-index", "--", "/dev/null", file.Path)
	if file.Status != reviewUntracked {
		ref, _ := reviewRef(repo, base)
		diffArgs = append(slices.Concat(reviewGitHardening, reviewDiffHardening), "-M", "--relative", ref, "--", file.Path)
		if file.From != "" {
			diffArgs = append(diffArgs, file.From)
		}
	}
	diffOutput, isCapped, err := gitOutCapped(repo, reviewDiffBytesMax, diffArgs...)
	if err != nil {
		return ReviewDiff{}, err
	}
	diffLines := strings.Split(diffOutput, "\n")
	isBinary := !strings.Contains(diffOutput, "\n@@") && slices.ContainsFunc(diffLines, func(line string) bool { return strings.HasPrefix(line, gitBinaryMarker) })
	if isBinary {
		return ReviewDiff{Binary: true}, nil
	}
	if len(diffLines) > reviewDiffLinesMax {
		diffLines, isCapped = diffLines[:reviewDiffLinesMax], true
	}
	return ReviewDiff{Diff: strings.Join(diffLines, "\n"), Truncated: isCapped}, nil
}
