// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import { IFlareContractRegistry } from "flare-periphery/src/coston2/IFlareContractRegistry.sol";
import { Script } from "forge-std/src/Script.sol";
import { FlareFlake } from "../src/FlareFlake.sol";

/// @title Deploy
/// @notice Deploys FlareFlake and writes instructionSender to DEPLOY_OUTPUT.
/// STAKE_TOKEN overrides the Coston2 faucet USDT0. FLARE_TEE_MANAGER overrides the registry.
contract Deploy is Script {
    IFlareContractRegistry public constant REGISTRY =
        IFlareContractRegistry(0xaD67FE66660Fb8dFE9d6b1b4240d8650e30F6019);

    /// @notice Faucet USDT0 on Coston2.
    address public constant COSTON2_USDT0 = 0xC1A5B41512496B80903D1f32d6dEa3a73212E71F;

    function run() external {
        address manager = vm.envOr("FLARE_TEE_MANAGER", address(0));
        if (manager == address(0)) manager = REGISTRY.getContractAddressByName("FlareTeeManager");
        address stakeToken = vm.envOr("STAKE_TOKEN", COSTON2_USDT0);

        vm.startBroadcast();
        FlareFlake flake = deploy(manager, stakeToken);
        vm.stopBroadcast();

        vm.createDir("deployments", true);
        string memory obj = "deploy";
        vm.serializeAddress(obj, "stakeToken", stakeToken);
        vm.writeJson(vm.serializeAddress(obj, "instructionSender", address(flake)), vm.envString("DEPLOY_OUTPUT"));
    }

    function deploy(address _manager, address _stakeToken) public returns (FlareFlake) {
        return new FlareFlake(_manager, _stakeToken);
    }
}
