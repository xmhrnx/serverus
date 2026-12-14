package widgets

// stackBelow is the width, in dp, under which n trailing elements go on
// their own line: room for the title and about 120dp for each.
func stackBelow(n int) int { return 200 + 120*n }
