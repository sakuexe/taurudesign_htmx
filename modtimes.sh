#!/usr/bin/env sh

find internal/templates -mindepth 1 -maxdepth 1 -type d | while read dir; do
    time=$(git log -1 --date=iso --format="%ad" -- "$dir" | sed "s/\s//g")
    name=$(basename "$dir")
    echo "$time $name"
done
