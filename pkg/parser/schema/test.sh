#!/bin/sh

echo "Testing AsymmetricFailproneSystem schema"
yajsv -s asymmetric_failprone_system.json 'test/asymmetric_failprone_system/*.json'
echo ""

