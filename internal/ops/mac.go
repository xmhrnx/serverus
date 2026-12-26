package ops

// macPath finds the tools Homebrew and Docker Desktop install, which
// neither an SSH command nor an app started from the Dock has on its
// PATH.
const macPath = `PATH="$PATH:/usr/local/bin:/opt/homebrew/bin:/usr/sbin:/sbin"; export PATH; `
