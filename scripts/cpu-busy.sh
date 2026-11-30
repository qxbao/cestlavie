#!/bin/sh
# Prints the share of the machine's CPU (0-100) busy over three seconds, read from /proc/stat (Linux, Git Bash/MSYS).
# make check samples it before its steps start: a run that overshoots the hard limit on a machine already busy
# with other work (a balance run, a build) is reported instead of failed (docs/workflow.md).
sample() { awk '/^cpu /{t=0; for(i=2;i<=NF;i++) t+=$i; idle=$5; if (NF>5) idle+=$6; print t, idle; exit}' /proc/stat; }
[ -r /proc/stat ] || { echo 0; exit 0; }
set -- $(sample); t1=$1 i1=$2
sleep 3
set -- $(sample); t2=$1 i2=$2
dt=$((t2 - t1)); [ "$dt" -gt 0 ] || { echo 0; exit 0; }
echo $(( 100 * (dt - (i2 - i1)) / dt ))
