package sound

import (
	"os/exec"
	"path/filepath"
	"strconv"
)

// process é um som em andamento.
type process interface {
	Wait() error
	Terminate() error
}

type command struct{ *exec.Cmd }

func (c command) Terminate() error { return c.Process.Kill() }

// candidates são os programas que tocam um WAV em cada sistema, na ordem de
// preferência, com os argumentos que vêm antes do arquivo.
func candidates(goos string) [][]string {
	switch goos {
	case "darwin":
		return [][]string{{"/usr/bin/afplay"}}
	case "linux":
		return [][]string{{"pw-play"}, {"paplay"}, {"aplay", "-q"}}
	default:
		return nil
	}
}

// paVolumeNorm é o volume 100% na escala do paplay.
const paVolumeNorm = 65536

// volumeArgs são os argumentos de volume de program, cada um com a sua escala. O
// aplay não tem controle de volume, e SystemVolume não passa argumento.
func volumeArgs(program string, percent int) []string {
	if percent == SystemVolume {
		return nil
	}
	linear := strconv.FormatFloat(float64(percent)/100, 'f', 2, 64)
	switch filepath.Base(program) {
	case "afplay":
		return []string{"-v", linear}
	case "pw-play":
		return []string{"--volume", linear}
	case "paplay":
		return []string{"--volume=" + strconv.Itoa(paVolumeNorm*percent/100)}
	default:
		return nil
	}
}

// findPlayer é o comando do primeiro programa instalado; nil se não há nenhum.
func findPlayer(goos string, lookPath func(string) (string, error)) []string {
	for _, argv := range candidates(goos) {
		if path, err := lookPath(argv[0]); err == nil {
			return append([]string{path}, argv[1:]...)
		}
	}
	return nil
}

func startCommand(argv []string) (process, error) {
	cmd := exec.Command(argv[0], argv[1:]...) // sem saída: vai para /dev/null
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return command{cmd}, nil
}
