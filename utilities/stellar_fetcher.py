#!/usr/bin/env python3

import json
import sys
from typing import Dict, List

import requests


STELLARBEAT_API = "https://radar.withobsrvr.com"
NODES_ENDPOINT = "/api/v1/nodes/"

# Set to True to map validators' identities to an incrementing counter.
# Set to False to use their public key fingerprints as identities.
USE_INTEGER_IDENTITIES = False

class IdentityMap():
    def __init__(self, map_to_integers: bool):
        self._data = {}
        self._map_to_integers = map_to_integers
        self._counter = 0
    
    def get_or_set(self, key: str) -> str:
        if key not in self._data:
            if self._map_to_integers:
                self._data[key] = self._counter
                self._counter += 1
            else:
                self._data[key] = key

        return self._data[key]

    def set(self, key: str, value: str):
        self._data[key] = value

def main():
    if len(sys.argv) != 2:
        _usage()
    path = sys.argv[1]

    stellar_config = _fetch_from_stellarbeat()
    asym_quorum_system = _parse_stellar(stellar_config)

    with open(path, "w") as f:
        json.dump(asym_quorum_system, f)
    print(f"Wrote asymmetric quorum system specification to file {path}")

def _usage():
    print("Usage: stellear_fetcher.py <output/path.json>")
    sys.exit(1)

def _fetch_from_stellarbeat():
    print("Loading Stellar quorum slice configuration from stellarbeat.io")
    response = requests.get(STELLARBEAT_API + NODES_ENDPOINT, headers={"Content-Type": "application/json"})
    if response.status_code != 200:
        error = f"Error retrieving quorums from Stellarbeat: Got status code {response.status_code} with response {response.text}"
        raise RuntimeError(error)

    try:
        return response.json()
    except requests.exceptions.JSONDecodeError as e:
        raise RuntimeError(f"Invalid JSON received from Stellarbeat: {e}")

def _parse_stellar(stellar_config: List[Dict]):
    assert isinstance(stellar_config, list)


    print(f"Parsing Stellar configuration. Got configurations of {len(stellar_config)} nodes.")

    validators = [v for v in stellar_config if v["isValidator"]]
    print(f"Limiting to validator nodes. Got {len(validators)} configurations.")

    asymmetric_quorum_system = []

    identity_map = IdentityMap(map_to_integers=USE_INTEGER_IDENTITIES)
    print("Parsing validators' quorum slices.")
    for validator in validators:
        public_key = validator["publicKey"]
        quorum_set = validator["quorumSet"]

        asymmetric_quorum_system.append({
            "PubKey": identity_map.get_or_set(public_key),
            "QuorumSystem": _parse_stellar_quorum_set(quorum_set, identity_map),
            "FailProneSystem": {},
            })

    return asymmetric_quorum_system

def _parse_stellar_quorum_set(quorum_set: dict, identity_map: IdentityMap):
    assert isinstance(quorum_set, dict)

    threshold = quorum_set["threshold"]
    validators = []
    for v in quorum_set["validators"]:
        validators.append(identity_map.get_or_set(v))
    inner = quorum_set["innerQuorumSets"]

    # Some sanity checks
    if len(inner) == 0 and len(validators) == 0:
        raise ValueError(f"Got empty quorum set containing neither validators, nor inner quorum sets: {repr(quorum_set)}")

    if len(inner) != 0:
        for qs in inner:
            validators.append(_parse_stellar_quorum_set(qs, identity_map))

    return { "select": threshold, "out-of": validators }

if __name__ == '__main__':
    main()
