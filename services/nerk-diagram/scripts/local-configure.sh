#!/bin/sh

mkdir -p /src/bin
mkdir -p /src/export

cp /build/plantuml.jar /src/bin/plantuml.jar

# TODO: reidenzon - Do NOT need this anymore?!
#java -jar /build/plantuml.jar -o /src/export/svg -tsvg /src/diagrams
