package tool

import (
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// jobsEnvVar lets the deployment set opengrep's job count explicitly,
// e.g. from the pod's CPU request.
const jobsEnvVar = "OPENGREP_JOBS"

const cgroupV2CPUMax = "/sys/fs/cgroup/cpu.max"

const cgroupV2MemoryMax = "/sys/fs/cgroup/memory.max"

// maxDefaultJobs caps the job count when neither the env var nor a CPU limit
// sets it. Tool pods have no CPU limit, so the CPU count is the whole node's,
// and every opengrep job holds its own files in memory. It matches the
// pod's CPU request in codacy-tools (Opengrep.scala).
const maxDefaultJobs = 4

// maxMemoryMiB is the largest heap opengrep may use. Past it, opengrep stops
// the file that crossed it and reports a file error, instead of the kernel
// killing the whole pod.
const maxMemoryMiB = 5000

// memoryLimitShare is the part of the container memory limit given to
// opengrep's heap. The rest covers what the heap limit does not count:
// each job's minor heap, the binary, GC overhead and this wrapper.
const memoryLimitShare = 0.7

// opengrepJobs returns the number of parallel jobs opengrep should use:
// the env var if set, else the cgroup CPU quota, else the number of CPUs
// capped at maxDefaultJobs.
func opengrepJobs() int {
	return jobsForQuota(cgroupV2CPUMax)
}

func jobsForQuota(path string) int {
	if jobs, err := strconv.Atoi(os.Getenv(jobsEnvVar)); err == nil && jobs > 0 {
		return jobs
	}
	if jobs, ok := cgroupJobs(path); ok {
		return jobs
	}
	return min(runtime.NumCPU(), maxDefaultJobs)
}

// cgroupJobs parses a cgroup v2 cpu.max file ("<quota> <period>" or "max <period>").
func cgroupJobs(path string) (int, bool) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	fields := strings.Fields(string(content))
	if len(fields) != 2 || fields[0] == "max" {
		return 0, false
	}
	quota, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, false
	}
	period, err := strconv.ParseFloat(fields[1], 64)
	if err != nil || period <= 0 || quota <= 0 {
		return 0, false
	}
	return max(1, int(math.Ceil(quota/period))), true
}

// opengrepMaxMemory returns the --max-memory value in MiB: maxMemoryMiB,
// lowered to fit the container memory limit when there is one.
func opengrepMaxMemory() int {
	return maxMemoryForLimit(cgroupV2MemoryMax)
}

func maxMemoryForLimit(path string) int {
	limitBytes, ok := cgroupMemoryLimit(path)
	if !ok {
		return maxMemoryMiB
	}
	share := int(float64(limitBytes) * memoryLimitShare / (1024 * 1024))
	return max(1, min(maxMemoryMiB, share))
}

// cgroupMemoryLimit parses a cgroup v2 memory.max file ("<bytes>" or "max").
func cgroupMemoryLimit(path string) (int64, bool) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	value := strings.TrimSpace(string(content))
	if value == "max" {
		return 0, false
	}
	limit, err := strconv.ParseInt(value, 10, 64)
	if err != nil || limit <= 0 {
		return 0, false
	}
	return limit, true
}
