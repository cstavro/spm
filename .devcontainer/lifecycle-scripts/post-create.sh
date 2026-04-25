#!/bin/bash

set -e

# Run all post-create scripts in the .devcontainer/lifecycle-scripts/post-create directory
# Scripts that start with an underscore will be ignored
# Scripts will be run in alphabetical order

for script in $(ls -1 ${CONTAINER_WORKSPACE_FOLDER}/.devcontainer/lifecycle-scripts/post-create/*.sh | sort); do
    # skip scripts that start with an underscore
    if [ -f "$script" ] && [[ "$(basename "$script")" != _* ]]; then
        echo "Running post-create script: $script"
        bash "$script"
    fi
done
