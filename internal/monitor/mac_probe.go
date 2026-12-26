package monitor

// macProbe is probeScript for macOS: the same sections, from the tools
// every Mac has. top's first sample covers the time since the Mac
// started, so it takes two, a second apart, and the last one counts.
const macProbe = `sh -c 'LC_ALL=C; export LC_ALL; PATH=/usr/bin:/bin:/usr/sbin:/sbin; export PATH
echo @@host; hostname
echo @@os; echo "$(sw_vers -productName) $(sw_vers -productVersion)"; uname -srm
echo @@uptime; date +%s; sysctl -n kern.boottime
echo @@loadavg; sysctl -n vm.loadavg
echo @@cpuinfo; sysctl -n machdep.cpu.brand_string; sysctl -n hw.logicalcpu
echo @@memsize; sysctl -n hw.memsize
echo @@vmstat; vm_stat
echo @@swap; sysctl -n vm.swapusage
echo @@mount; mount
echo @@df; df -Pk 2>/dev/null
echo @@ioreg; ioreg -r -c IOBlockStorageDriver -w 0 2>/dev/null | grep "\"Statistics\""
echo @@netstat; netstat -ibn
echo @@procs; ps -Axo pid= | wc -l
echo @@top; top -l 2 -n 0 -s 1 | grep "^CPU usage"
echo @@end'
`
