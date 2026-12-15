//go:build !windows

package files

type processMemory struct {
	WorkingSet   uint64
	PrivateBytes uint64
}

func readProcessMemory() (processMemory, error) {
	return processMemory{}, nil
}
