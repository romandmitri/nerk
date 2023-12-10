DIAGRAM_CONTAINER := nerk-diagram
DIAGRAM_DIRECTORY := $$(pwd)/services/nerk-diagram

nerk-diagram-local-configure-post:
	@ docker exec -it ${DIAGRAM_CONTAINER} scripts/local-configure.sh

nerk-diagram-local-bash:
	@ docker exec -it ${DIAGRAM_CONTAINER} bash

nerk-diagram-local-bash-root:
	@ docker exec -it --user root ${DIAGRAM_CONTAINER} bash

nerk-diagram-local-export:
	@ docker exec -it ${DIAGRAM_CONTAINER} java -jar bin/plantuml.jar -o /src/export/svg -tsvg /src/diagrams

nerk-diagram-local-gui:
	@ # Running this make target for the first?! Do this...
	@ # On Mac, run "brew install --cask xquartz" then restart!
	@ xhost +
	@ docker exec -it -e DISPLAY=:0 ${DIAGRAM_CONTAINER} java -jar bin/plantuml.jar -gui -tpng -o /src/export/gui /src/diagrams

# ================== RUNNER ===============================
# TODO: reidenzon - Finish this!

# ================== CLUSTER ===============================
# TODO: reidenzon - Finish this!
