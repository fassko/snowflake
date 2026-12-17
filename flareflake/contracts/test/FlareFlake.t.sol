// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import { MessageHashUtils } from "@openzeppelin-contracts/utils/cryptography/MessageHashUtils.sol";
import { MockFlareTeeManager } from "fcc-extension-scaffold/test/MockFlareTeeManager.sol";
import { IFlareContractRegistry } from "flare-periphery/src/coston2/IFlareContractRegistry.sol";
import { IMachineManager } from "flare-periphery/src/coston2/IMachineManager.sol";
import { Test } from "forge-std/src/Test.sol";
import { Deploy } from "../script/Deploy.s.sol";
import { PostRegister } from "../script/PostRegister.s.sol";
import { FlareFlake } from "../src/FlareFlake.sol";

contract MockERC20 {
    mapping(address => uint256) public balanceOf;
    mapping(address => mapping(address => uint256)) public allowance;

    function mint(address to, uint256 amount) external {
        balanceOf[to] += amount;
    }

    function approve(address spender, uint256 amount) external returns (bool) {
        allowance[msg.sender][spender] = amount;
        return true;
    }

    function transfer(address to, uint256 amount) external returns (bool) {
        balanceOf[msg.sender] -= amount;
        balanceOf[to] += amount;
        return true;
    }

    function transferFrom(address from, address to, uint256 amount) external returns (bool) {
        allowance[from][msg.sender] -= amount;
        balanceOf[from] -= amount;
        balanceOf[to] += amount;
        return true;
    }
}

contract FlareFlakeTest is Test {
    MockFlareTeeManager internal manager;
    MockERC20 internal token;
    FlareFlake internal sender;
    uint256 internal fee;
    address internal tee;
    uint256 internal teeKey;
    address internal alice = makeAddr("alice");
    address internal bob = makeAddr("bob");
    address internal carol = makeAddr("carol");
    uint64 internal closesAt;
    uint64 internal resolveAt;
    uint64 internal refundAt;

    function setUp() public {
        manager = new MockFlareTeeManager();
        token = new MockERC20();
        sender = new FlareFlake(address(manager), address(token));
        manager.setInstructionsSender(address(sender));
        sender.setExtensionId(manager.EXTENSION_ID());
        fee = manager.FEE_PER_TEE();
        (tee, teeKey) = makeAddrAndKey("tee");
        address[] memory ids = new address[](1);
        ids[0] = tee;
        manager.setTees(ids);
        sender.setStakeBounds(1, 1_000_000);
        vm.deal(address(this), 10 ether);
        vm.deal(alice, 10 ether);
        vm.deal(bob, 10 ether);
        vm.deal(carol, 10 ether);
    }

    function test_DefaultsAndDigest() public {
        FlareFlake fresh = new FlareFlake(address(manager), address(token));
        assertEq(fresh.minStake(), 1_000_000);
        assertEq(fresh.maxStake(), 1_000_000_000);
        assertEq(fresh.MAX_FLAKE_SIZE(), 270);
        assertEq(fresh.feeBps(), 0);

        bytes memory sides = hex"09";
        assertEq(
            fresh.resultDigest(1, 2, 12, -1, 1, sides),
            bytes32(0x893f9cf1fa88a4da88c7cf10fec8ad70996d3e967c36afabca3d6262d718d483)
        );
    }

    function test_MatchesTheOpenFixture() public {
        string memory fixture = vm.readFile("../conformance/02-open.json");
        bytes memory payload = vm.parseJsonBytes(fixture, ".message");
        (uint64 market, uint64 closes, uint64 resolve) = abi.decode(payload, (uint64, uint64, uint64));
        assertEq(market, 1);
        vm.warp(closes - 1);
        uint256 price = sender.quoteFee(sender.OP_TYPE_FLAKE(), sender.OP_COMMAND_OPEN());
        sender.openMarket{ value: price }(closes, resolve, resolve + 1 days);

        (bytes32 opType, bytes32 opCommand,,,) = manager.sent();
        assertEq(opType, opName(vm.parseJsonString(fixture, ".opType")));
        assertEq(opCommand, opName(vm.parseJsonString(fixture, ".opCommand")));
        assertEq(manager.sentMessage(), payload);
    }

    function test_PayoutAndDust() public {
        _open();
        _flake(alice, 1);
        _flake(bob, 2);
        _flake(carol, 10);
        _closeAndSettle();

        // YES, YES, NO. Losing pool 10, two winners staking 1 and 2.
        sender.submitResult(1, _signed(teeKey, 1, 3, 12, -1, sender.OUTCOME_YES(), hex"25"));

        assertEq(sender.previewPayout(1, 1), 4);
        assertEq(sender.previewPayout(1, 2), 8);
        assertEq(sender.previewPayout(1, 3), 0);
        assertEq(sender.liability(), 12);

        sender.withdrawToken(address(this));
        assertEq(token.balanceOf(address(this)), 1, "rounding dust");

        vm.prank(alice);
        sender.claim(1, 1);
        vm.prank(bob);
        sender.claim(1, 2);
        vm.prank(carol);
        sender.claim(1, 3);
        assertEq(token.balanceOf(alice), 4);
        assertEq(token.balanceOf(bob), 8);
        assertEq(token.balanceOf(carol), 0);
        assertEq(sender.liability(), 0);

        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(FlareFlake.AlreadyClaimed.selector, 1, 1));
        sender.claim(1, 1);
    }

    function test_FeeLeavesTheLosingPool() public {
        sender.setFeeBps(200);
        _open();
        _flake(alice, 100);
        _flake(bob, 300);
        _flake(carol, 200);
        _closeAndSettle();
        // YES, YES, NO. Losing 200, fee 4, distributable 196.
        sender.submitResult(1, _signed(teeKey, 1, 3, 20, 20, sender.OUTCOME_YES(), hex"25"));
        assertEq(sender.previewPayout(1, 1), 149);
        assertEq(sender.previewPayout(1, 2), 447);
        assertEq(sender.previewPayout(1, 3), 0);
        assertEq(token.balanceOf(address(sender)) - sender.liability(), 4);
    }

    function test_NoWinnerRefundsEveryone() public {
        _open();
        _flake(alice, 5);
        _closeAndSettle();
        // The only flake is NO, and the outcome is YES.
        sender.submitResult(1, _signed(teeKey, 1, 1, 0, -1, sender.OUTCOME_YES(), hex"02"));
        assertEq(sender.previewPayout(1, 1), 5);
        vm.prank(alice);
        sender.claim(1, 1);
        assertEq(token.balanceOf(alice), 5);
    }

    function test_InvalidFlakeIsRefunded() public {
        _open();
        _flake(alice, 10);
        _flake(bob, 5);
        _closeAndSettle();
        // YES, then invalid. Nobody bet NO.
        sender.submitResult(1, _signed(teeKey, 1, 2, 12, 12, sender.OUTCOME_YES(), hex"01"));
        assertEq(sender.previewPayout(1, 1), 10);
        assertEq(sender.previewPayout(1, 2), 5);
    }

    function test_RefundAfterTheDeadline() public {
        _open();
        _flake(alice, 7);
        vm.warp(refundAt + 1);
        vm.prank(alice);
        sender.claim(1, 1);
        assertEq(token.balanceOf(alice), 7);
    }

    function test_CancelRefunds() public {
        _open();
        _flake(alice, 4);
        sender.cancelMarket(1);
        vm.prank(alice);
        sender.claim(1, 1);
        assertEq(token.balanceOf(alice), 4);
    }

    function test_RevertWhen_ResultIsWrong() public {
        _open();
        _flake(alice, 1);
        _closeAndSettle();
        bytes memory badCount = _signed(teeKey, 1, 0, 12, -1, sender.OUTCOME_YES(), "");
        vm.expectRevert(abi.encodeWithSelector(FlareFlake.WrongBetCount.selector, 0, 1));
        sender.submitResult(1, badCount);

        (address other, uint256 otherKey) = makeAddrAndKey("other");
        manager.setTee(other, manager.EXTENSION_ID(), IMachineManager.TeeStatus.PRODUCTION);
        bytes memory badSigner = _signed(otherKey, 1, 1, 12, -1, sender.OUTCOME_YES(), hex"01");
        vm.expectRevert(abi.encodeWithSelector(FlareFlake.WrongTee.selector, other, tee));
        sender.submitResult(1, badSigner);
    }

    function test_RevertWhen_BettingIsClosedOrCiphertextIsShort() public {
        uint64 id = _open();
        token.mint(alice, 2);
        vm.startPrank(alice);
        token.approve(address(sender), 2);
        vm.expectRevert(abi.encodeWithSelector(FlareFlake.BadCiphertext.selector, 3));
        sender.dropFlake{ value: fee }(1, 1, hex"010203");
        vm.stopPrank();

        bytes memory flake = new bytes(sender.MAX_FLAKE_SIZE());
        vm.warp(closesAt + 1);
        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(FlareFlake.BettingClosed.selector, id));
        sender.dropFlake{ value: fee }(1, 1, flake);

        vm.expectRevert(abi.encodeWithSelector(FlareFlake.TooEarly.selector, id));
        sender.settle{ value: fee }(id);
    }

    function test_DeployAndPostRegister() public {
        Deploy d = new Deploy();
        string memory out = "deployments/test-deploy.json";
        vm.setEnv("DEPLOY_OUTPUT", out);
        vm.setEnv("FLARE_TEE_MANAGER", vm.toString(address(0)));
        vm.setEnv("STAKE_TOKEN", vm.toString(address(token)));
        vm.mockCall(
            address(d.REGISTRY()),
            abi.encodeCall(IFlareContractRegistry.getContractAddressByName, ("FlareTeeManager")),
            abi.encode(address(manager))
        );
        d.run();
        FlareFlake deployed = FlareFlake(vm.parseJsonAddress(vm.readFile(out), ".instructionSender"));
        assertEq(deployed.flareTeeManager(), address(manager));
        assertEq(address(deployed.stakeToken()), address(token));
        vm.removeFile(out);

        vm.prank(DEFAULT_SENDER);
        FlareFlake fresh = new FlareFlake(address(manager), address(token));
        manager.setInstructionsSender(address(fresh));
        vm.setEnv("INSTRUCTION_SENDER", vm.toString(address(fresh)));
        vm.setEnv("EXTENSION_ID", vm.toString(manager.EXTENSION_ID()));
        PostRegister p = new PostRegister();
        p.run();
        assertEq(fresh.extensionId(), manager.EXTENSION_ID());
        p.run();
    }

    function _open() internal returns (uint64) {
        closesAt = uint64(block.timestamp + 1 days);
        resolveAt = uint64(block.timestamp + 2 days);
        refundAt = uint64(block.timestamp + 9 days);
        return sender.openMarket{ value: fee }(closesAt, resolveAt, refundAt);
    }

    function _closeAndSettle() internal {
        uint64 when = closesAt > resolveAt ? closesAt : resolveAt;
        vm.warp(when + 1);
        sender.settle{ value: fee }(1);
    }

    function _flake(address who, uint256 amount) internal returns (uint64) {
        return _flakeRaw(who, amount, new bytes(sender.MAX_FLAKE_SIZE()));
    }

    function _flakeRaw(address who, uint256 amount, bytes memory ciphertext) internal returns (uint64 number) {
        token.mint(who, amount);
        vm.startPrank(who);
        token.approve(address(sender), amount);
        number = sender.dropFlake{ value: fee }(1, amount, ciphertext);
        vm.stopPrank();
    }

    function _signed(uint256 key, uint64 market, uint64 n, int32 snow, int32 meteo, uint8 outcome, bytes memory sides)
        internal
        view
        returns (bytes memory)
    {
        bytes32 digest = sender.resultDigest(market, n, snow, meteo, outcome, sides);
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(key, MessageHashUtils.toEthSignedMessageHash(digest));
        return abi.encode(market, n, snow, meteo, outcome, sides, abi.encodePacked(r, s, v));
    }
}

/// @dev An op name as Go and Solidity pad it.
function opName(string memory _name) pure returns (bytes32) {
    // forge-lint: disable-next-line(unsafe-typecast)
    return bytes32(bytes(_name));
}
