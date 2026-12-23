set -eu
cp lab-work /tmp/sentinel-lab
touch /tmp/sentinel.test
date +%s.%N
/tmp/sentinel-lab 6000 10000
date +%s.%N
