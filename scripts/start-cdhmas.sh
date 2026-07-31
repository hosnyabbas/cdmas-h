#!/bin/bash

echo "================================="
echo " Starting CDHMAS Environment"
echo "================================="

echo ""
echo "[1] Checking Fabric network..."

if docker ps | grep -q peer0.org1.example.com; then
    echo "✓ Fabric network is running"
else
    echo "Fabric network is not running"
    echo "Starting Fabric..."

    cd ~/fabric-samples/test-network

    ./network.sh up createChannel

    if [ $? -ne 0 ]; then
        echo "Fabric startup failed"
        exit 1
    fi
fi


echo ""
echo "[2] Configuring Fabric CLI..."

export FABRIC_CFG_PATH=$HOME/fabric-samples/config

export CORE_PEER_LOCALMSPID=Org1MSP

export CORE_PEER_TLS_ENABLED=true

export CORE_PEER_TLS_ROOTCERT_FILE=$HOME/fabric-samples/test-network/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt

export CORE_PEER_MSPCONFIGPATH=$HOME/fabric-samples/test-network/organizations/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp

export CORE_PEER_ADDRESS=localhost:7051


echo ""
echo "[3] Checking CDHMAS chaincode..."

peer lifecycle chaincode querycommitted \
-C mychannel \
-n cdhmas


if [ $? -ne 0 ]; then
    echo ""
    echo "WARNING: cdhmas chaincode is not committed"
    echo "Deploy chaincode before running planner"
else
    echo ""
    echo "✓ CDHMAS Fabric governance ready"
fi


echo ""
echo "================================="
echo " Environment Ready"
echo "================================="

echo ""
echo "Start Event Gateway:"
echo "cd ~/CDHMAS && go run ./cmd/eventgateway"

echo ""
echo "Start Visualizer:"
echo "cd ~/CDHMAS/cmd/visualizer && python3 -m http.server 8000"

echo ""
echo "Start Planner:"
echo "cd ~/CDHMAS && go run ./cmd/planner"
