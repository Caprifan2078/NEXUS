package localplanner

// Working set is resident physical memory (including shared/mapped pages).
// Private commit is not resident RAM. Peak working set is process lifetime peak.
type comparisonMemory struct{
 Known bool
 WorkingSetBytes uint64
 PeakWorkingSetBytes uint64
 PrivateCommitBytes uint64
}
