// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import { Script } from "forge-std/src/Script.sol";
import { FlareFlake } from "../src/FlareFlake.sol";

/// @title PostRegister
/// @notice Binds INSTRUCTION_SENDER to EXTENSION_ID. Re-running with the same id changes nothing.
contract PostRegister is Script {
    function run() external {
        FlareFlake flake = FlareFlake(vm.envAddress("INSTRUCTION_SENDER"));
        uint256 id = vm.envUint("EXTENSION_ID");
        if (flake.extensionId() == id) return;

        vm.startBroadcast();
        flake.setExtensionId(id);
        vm.stopBroadcast();
    }
}
