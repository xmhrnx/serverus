package monitor

// windowsProbe prints a Reading's data as JSON. The performance classes
// are the raw ones, whose counters are cumulative, and unlike
// Get-Counter's their names don't depend on Windows' language.
// Everything past the operating system's own class is optional: a
// server can lack some counters, or the right to read them.
const windowsProbe = `$o=Get-CimInstance Win32_OperatingSystem
$ErrorActionPreference='SilentlyContinue'
$r='Win32_PerfRawData_'
$c=@(Get-CimInstance ($r+'PerfOS_Processor')|?{$_.Name -ne '_Total'}|Sort-Object {[int]$_.Name}|%{,@($_.PercentUserTime,$_.PercentPrivilegedTime,$_.PercentIdleTime,$_.PercentInterruptTime,$_.PercentDPCTime)})
$d=@(Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=2 or DriveType=3'|?{$_.Size}|%{@{d=$_.DeviceID;f=$_.FileSystem;s=$_.Size;a=$_.FreeSpace}})
$i=@(Get-CimInstance ($r+'PerfDisk_PhysicalDisk')|?{$_.Name -ne '_Total'}|%{@{n=$_.Name;r=$_.DiskReadBytesPersec;w=$_.DiskWriteBytesPersec}})
$n=@(Get-CimInstance ($r+'Tcpip_NetworkInterface')|%{@{n=$_.Name;r=$_.BytesReceivedPersec;t=$_.BytesSentPersec}})
$t=@(Get-CimInstance -Namespace root/wmi MSAcpi_ThermalZoneTemperature|%{@{n=$_.InstanceName;t=$_.CurrentTemperature;c=$_.CriticalTripPoint}})
$g=@(Get-CimInstance Win32_PageFileUsage)
@{host=$o.CSName;os=$o.Caption;ver=$o.Version;arch=$o.OSArchitecture
up=[int64]($o.LocalDateTime-$o.LastBootUpTime).TotalSeconds
cpu=(Get-ItemProperty HKLM:\HARDWARE\DESCRIPTION\System\CentralProcessor\0).ProcessorNameString
mem=$o.TotalVisibleMemorySize;free=$o.FreePhysicalMemory;procs=$o.NumberOfProcesses
swap=[int64]($g|measure AllocatedBaseSize -Sum).Sum;swapused=[int64]($g|measure CurrentUsage -Sum).Sum
cores=$c;disks=$d;io=$i;net=$n;temps=$t}|ConvertTo-Json -Compress -Depth 4`
