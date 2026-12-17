// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import { ExtensionBase } from "fcc-extension-scaffold/src/ExtensionBase.sol";

/// @notice The stake token. Coston2 USDT0 returns bool; a token that doesn't is not supported.
interface IERC20 {
    function transfer(address to, uint256 amount) external returns (bool);
    function transferFrom(address from, address to, uint256 amount) external returns (bool);
    function balanceOf(address account) external view returns (uint256);
}

/// @title FlareFlake
/// @notice Sealed YES/NO flakes on whether Rīga has snow. Stakes are public. The side is
/// ECIES-encrypted to the market's TEE, which later signs the LVĢMC reading and the sides.
/// @dev NOTE: the deployer owns this contract, with the fee, the stake bounds and, through
/// fce deploy, the extension in the registry, which decides what code its machines run.
/// Secure that key, or move both (for example to a multisig), before a public market.
/// Real-money betting is regulated. This contract is for Coston2 faucet USDT0.
contract FlareFlake is ExtensionBase {
    /// @notice The extension's op type, the Go side's OPTypeFlake.
    // forge-lint: disable-next-line(unsafe-typecast)
    bytes32 public constant OP_TYPE_FLAKE = bytes32("FLAKE");
    // forge-lint: disable-next-line(unsafe-typecast)
    bytes32 public constant OP_COMMAND_OPEN = bytes32("OPEN");
    // forge-lint: disable-next-line(unsafe-typecast)
    bytes32 public constant OP_COMMAND_BET = bytes32("BET");
    // forge-lint: disable-next-line(unsafe-typecast)
    bytes32 public constant OP_COMMAND_SETTLE = bytes32("SETTLE");

    /// @notice The tag opening every result the TEE signs, the Go side's resultTag.
    // forge-lint: disable-next-line(unsafe-typecast)
    bytes32 public constant RESULT_TAG = bytes32("FLAKE_RESULT_V1");

    /// @notice Every ciphertext is this long: the plaintext is fixed width and ECIES adds 113 bytes.
    uint256 public constant MAX_FLAKE_SIZE = 270;

    /// @notice submitResult walks every flake. Above this the transaction would not fit a block.
    uint64 public constant MAX_BETS = 128;

    /// @notice 200 is 2% of the losing pool. The demo leaves the fee at 0.
    uint16 public constant MAX_FEE_BPS = 200;

    /// @notice 1 cm of snow, in millimetres. The TEE applies the same threshold.
    int32 public constant SNOW_YES_MM = 10;

    uint8 public constant SIDE_INVALID = 0;
    uint8 public constant SIDE_YES = 1;
    uint8 public constant SIDE_NO = 2;
    uint8 public constant OUTCOME_YES = 1;
    uint8 public constant OUTCOME_NO = 2;

    enum Status {
        None,
        Open,
        Settled,
        Refunding,
        Cancelled
    }

    struct Market {
        address teeId;
        uint64 closesAt;
        uint64 resolveAt;
        uint64 refundAfter;
        uint64 betCount;
        Status status;
        int32 snowMm;
        int32 openMeteoMm;
        uint8 outcome;
        uint16 feeBps;
        bool poolsReady;
        bool refundAll;
        uint256 yesPool;
        uint256 noPool;
        uint256 invalidStake;
        uint256 feeOnLosing;
        uint256 totalStaked;
        bytes sides;
    }

    struct Bet {
        address bettor;
        uint256 amount;
        bytes32 cipherHash;
        bool claimed;
    }

    IERC20 public immutable stakeToken;

    /// @notice USDT0 still owed to bettors. The owner can withdraw only the surplus.
    uint256 public liability;

    uint16 public feeBps;
    uint256 public minStake;
    uint256 public maxStake;

    uint64 public marketCount;

    mapping(uint64 market => Market) public markets;
    mapping(uint64 market => mapping(uint64 number => Bet)) public bets;

    event MarketOpened(
        uint64 indexed market,
        address teeId,
        uint64 closesAt,
        uint64 resolveAt,
        uint64 refundAfter,
        bytes32 instructionId
    );
    event FlakeDropped(
        uint64 indexed market,
        uint64 indexed number,
        address indexed bettor,
        uint256 amount,
        bytes ciphertext,
        bytes32 instructionId
    );
    event FlakeResent(uint64 indexed market, uint64 indexed number, bytes32 instructionId);
    event SettleRequested(uint64 indexed market, uint64 bets, bytes32 instructionId);
    event MarketSettled(uint64 indexed market, int32 snowMm, int32 openMeteoMm, uint8 outcome, bool refundAll);
    event RefundsEnabled(uint64 indexed market);
    event MarketCancelled(uint64 indexed market);
    event Claimed(uint64 indexed market, uint64 indexed number, address indexed bettor, uint256 payout);
    event StakeBoundsSet(uint256 minStake, uint256 maxStake);
    event FeeSet(uint16 feeBps);
    event TokenWithdrawn(address indexed to, uint256 amount);

    error ZeroToken();
    error BadTimes();
    error MarketNotOpen(uint64 market);
    error BettingClosed(uint64 market);
    error BettingOpen(uint64 market);
    error TooEarly(uint64 market);
    error StakeOutOfRange(uint256 amount);
    error BadCiphertext(uint256 size);
    error MarketFull(uint64 market);
    error NotTheFlake(uint64 market, uint64 number);
    error NotBettor(address bettor);
    error AlreadyClaimed(uint64 market, uint64 number);
    error NotReady(uint64 market);
    error NoBet(uint64 market, uint64 number);
    error WrongMarket(uint64 got, uint64 want);
    error WrongBetCount(uint64 bets, uint64 expected);
    error WrongTee(address signer, address teeId);
    error BadOutcome(uint8 outcome);
    error BadSides(uint256 size, uint256 expected);
    error FeeTooHigh(uint16 feeBps);
    error BadStakeBounds();
    error NothingToWithdraw();
    error TransferFailed();
    error TooEarlyToRefund(uint64 market, uint64 refundAfter);

    /// @param _flareTeeManager The FlareTeeManager diamond.
    /// @param _stakeToken USDT0, or a mock with the same bool-returning surface.
    constructor(address _flareTeeManager, address _stakeToken) ExtensionBase(_flareTeeManager) {
        require(_stakeToken != address(0), ZeroToken());
        stakeToken = IERC20(_stakeToken);
        minStake = 1_000_000;
        maxStake = 1_000_000_000;
    }

    function setFeeBps(uint16 _feeBps) external onlyOwner {
        require(_feeBps <= MAX_FEE_BPS, FeeTooHigh(_feeBps));
        feeBps = _feeBps;
        emit FeeSet(_feeBps);
    }

    function setStakeBounds(uint256 _minStake, uint256 _maxStake) external onlyOwner {
        require(_minStake > 0 && _maxStake >= _minStake, BadStakeBounds());
        minStake = _minStake;
        maxStake = _maxStake;
        emit StakeBoundsSet(_minStake, _maxStake);
    }

    /// @notice Opens a market on a random production TEE. Bettors encrypt to that TEE's key.
    /// `_resolveAt` is the observation's moment; the TEE reads 08:00 Europe/Riga on that
    /// calendar date. Pay at least quoteFee(OP_TYPE_FLAKE, OP_COMMAND_OPEN).
    function openMarket(uint64 _closesAt, uint64 _resolveAt, uint64 _refundAfter)
        external
        payable
        onlyOwner
        chargesFees
        returns (uint64 _market)
    {
        // a validator moves the timestamp by seconds; the windows are hours or days
        // forge-lint: disable-next-line(block-timestamp)
        require(_closesAt > block.timestamp && _closesAt < _resolveAt && _resolveAt < _refundAfter, BadTimes());
        address[] memory teeIds = _randomTee();
        _market = ++marketCount;
        Market storage created = markets[_market];
        created.teeId = teeIds[0];
        created.closesAt = _closesAt;
        created.resolveAt = _resolveAt;
        created.refundAfter = _refundAfter;
        created.status = Status.Open;
        bytes32 id = _send(teeIds, OP_TYPE_FLAKE, OP_COMMAND_OPEN, abi.encode(_market, _closesAt, _resolveAt));
        emit MarketOpened(_market, teeIds[0], _closesAt, _resolveAt, _refundAfter, id);
    }

    /// @notice Drops a flake. `_ciphertext` is the fixed-width plaintext encrypted to the market TEE.
    /// The amount is public. Pay at least quoteFee(OP_TYPE_FLAKE, OP_COMMAND_BET), and approve the stake.
    function dropFlake(uint64 _market, uint256 _amount, bytes calldata _ciphertext)
        external
        payable
        chargesFees
        returns (uint64 _number)
    {
        Market storage m = _open(_market);
        // forge-lint: disable-next-line(block-timestamp)
        require(block.timestamp <= m.closesAt, BettingClosed(_market));
        require(_amount >= minStake && _amount <= maxStake, StakeOutOfRange(_amount));
        require(_ciphertext.length == MAX_FLAKE_SIZE, BadCiphertext(_ciphertext.length));
        require(m.betCount < MAX_BETS, MarketFull(_market));

        require(stakeToken.transferFrom(msg.sender, address(this), _amount), TransferFailed());
        _number = ++m.betCount;
        m.totalStaked += _amount;
        liability += _amount;
        bets[_market][_number] = Bet({
            bettor: msg.sender,
            amount: _amount,
            cipherHash: keccak256(abi.encode(msg.sender, _amount, _ciphertext)),
            claimed: false
        });
        bytes32 id = _sendTo(m.teeId, OP_COMMAND_BET, abi.encode(_market, _number, msg.sender, _amount, _ciphertext));
        emit FlakeDropped(_market, _number, msg.sender, _amount, _ciphertext, id);
    }

    /// @notice Sends flake `_number` again, for one the pipeline lost. Anyone may, with the
    /// original bettor, amount and ciphertext.
    function resendBet(uint64 _market, uint64 _number, address _bettor, uint256 _amount, bytes calldata _ciphertext)
        external
        payable
        chargesFees
        returns (bytes32 _instructionId)
    {
        Market storage m = _open(_market);
        Bet storage b = bets[_market][_number];
        require(
            b.cipherHash == keccak256(abi.encode(_bettor, _amount, _ciphertext)) && b.cipherHash != bytes32(0),
            NotTheFlake(_market, _number)
        );
        _instructionId = _sendTo(m.teeId, OP_COMMAND_BET, abi.encode(_market, _number, _bettor, _amount, _ciphertext));
        emit FlakeResent(_market, _number, _instructionId);
    }

    /// @notice Asks the TEE for the signed outcome, once betting has closed and `_resolveAt` has
    /// passed. Send it again while the TEE answers that a bet is missing.
    function settle(uint64 _market) external payable chargesFees returns (bytes32 _instructionId) {
        Market storage m = _open(_market);
        // forge-lint: disable-next-line(block-timestamp)
        require(block.timestamp > m.closesAt, BettingOpen(_market));
        // forge-lint: disable-next-line(block-timestamp)
        require(block.timestamp >= m.resolveAt, TooEarly(_market));
        _instructionId = _sendTo(m.teeId, OP_COMMAND_SETTLE, abi.encode(_market, m.betCount));
        emit SettleRequested(_market, m.betCount, _instructionId);
    }

    struct Signed {
        uint64 n;
        int32 snowMm;
        int32 openMeteoMm;
        uint8 outcome;
        bytes sides;
    }

    /// @notice Stores the TEE's outcome and the pool totals. `_result` is
    /// abi.encode(market, bets, snowMm, openMeteoMm, outcome, sides, signature).
    function submitResult(uint64 _market, bytes calldata _result) external {
        Market storage m = _open(_market);
        Signed memory signed = _verified(_market, m.teeId, m.betCount, _result);
        _commit(_market, m, signed);
    }

    function _verified(uint64 _market, address _teeId, uint64 _betCount, bytes calldata _result)
        internal
        view
        returns (Signed memory _signed)
    {
        uint64 got;
        bytes memory signature;
        (got, _signed.n, _signed.snowMm, _signed.openMeteoMm, _signed.outcome, _signed.sides, signature) =
            abi.decode(_result, (uint64, uint64, int32, int32, uint8, bytes, bytes));
        require(got == _market, WrongMarket(got, _market));
        require(_signed.n == _betCount, WrongBetCount(_signed.n, _betCount));
        require(_signed.outcome == OUTCOME_YES || _signed.outcome == OUTCOME_NO, BadOutcome(_signed.outcome));
        _checkSides(_signed.n, _signed.sides.length);
        address signer = _teeSigner(
            resultDigest(_market, _signed.n, _signed.snowMm, _signed.openMeteoMm, _signed.outcome, _signed.sides),
            signature
        );
        require(signer == _teeId, WrongTee(signer, _teeId));
    }

    function _checkSides(uint64 _n, uint256 _length) internal pure {
        uint256 need = (uint256(_n) + 3) / 4;
        require(_length == need, BadSides(_length, need));
    }

    function _commit(uint64 _market, Market storage _m, Signed memory _signed) internal {
        Pools memory pools = _tally(_market, _signed.n, _signed.sides, _signed.outcome);
        uint256 stakes = _m.totalStaked;
        require(pools.yesPool + pools.noPool + pools.invalidStake == stakes, WrongBetCount(_signed.n, _m.betCount));
        require(pools.obligations <= stakes, NothingToWithdraw());
        liability -= stakes - pools.obligations;
        _write(_market, _m, _signed, pools);
    }

    function _write(uint64 _market, Market storage _m, Signed memory _signed, Pools memory _pools) internal {
        _m.status = Status.Settled;
        _m.snowMm = _signed.snowMm;
        _m.openMeteoMm = _signed.openMeteoMm;
        _m.outcome = _signed.outcome;
        _m.feeBps = feeBps;
        _m.poolsReady = true;
        _m.refundAll = _pools.refundAll;
        _m.yesPool = _pools.yesPool;
        _m.noPool = _pools.noPool;
        _m.invalidStake = _pools.invalidStake;
        _m.feeOnLosing = _pools.feeOnLosing;
        _m.sides = _signed.sides;
        emit MarketSettled(_market, _signed.snowMm, _signed.openMeteoMm, _signed.outcome, _pools.refundAll);
    }

    /// @notice Opens refunds once `refundAfter` has passed with no result. Anyone may call it.
    function enableRefunds(uint64 _market) external {
        Market storage m = markets[_market];
        if (m.status == Status.Refunding) return;
        require(m.status == Status.Open, MarketNotOpen(_market));
        // forge-lint: disable-next-line(block-timestamp)
        require(block.timestamp > m.refundAfter, TooEarlyToRefund(_market, m.refundAfter));
        m.status = Status.Refunding;
        emit RefundsEnabled(_market);
    }

    /// @notice Cancels an open market. Every flake can then be claimed back at its stake.
    function cancelMarket(uint64 _market) external onlyOwner {
        Market storage m = _open(_market);
        m.status = Status.Cancelled;
        emit MarketCancelled(_market);
    }

    /// @notice Pays the caller their payout, or their stake back when the flake was invalid,
    /// the market refunds, or nobody bet the winning side.
    function claim(uint64 _market, uint64 _number) external {
        Bet storage b = bets[_market][_number];
        require(b.amount != 0, NoBet(_market, _number));
        require(b.bettor == msg.sender, NotBettor(b.bettor));
        require(!b.claimed, AlreadyClaimed(_market, _number));
        uint256 payout = previewPayout(_market, _number);
        b.claimed = true;
        liability -= payout;
        if (payout != 0) require(stakeToken.transfer(msg.sender, payout), TransferFailed());
        emit Claimed(_market, _number, msg.sender, payout);
    }

    /// @notice The payout `claim` would transfer. Reverts while the market is still open and
    /// inside its refund deadline.
    function previewPayout(uint64 _market, uint64 _number) public view returns (uint256) {
        Bet storage b = bets[_market][_number];
        require(b.amount != 0, NoBet(_market, _number));
        Market storage m = markets[_market];
        if (m.status == Status.Cancelled || m.status == Status.Refunding || _deadlineOpen(m)) return b.amount;
        require(m.status == Status.Settled && m.poolsReady, NotReady(_market));
        return _settledPayout(b.amount, m, _number);
    }

    function _settledPayout(uint256 _amount, Market storage _m, uint64 _number) internal view returns (uint256) {
        if (_m.refundAll) return _amount;
        uint8 side = sideAt(_m.sides, _number);
        if (side != SIDE_YES && side != SIDE_NO) return _amount;
        if (side != _m.outcome) return 0;
        return _share(_amount, _m);
    }

    function _share(uint256 _amount, Market storage _m) internal view returns (uint256) {
        uint256 winning = _m.outcome == OUTCOME_YES ? _m.yesPool : _m.noPool;
        uint256 losing = _m.outcome == OUTCOME_YES ? _m.noPool : _m.yesPool;
        return _amount + (_amount * (losing - _m.feeOnLosing)) / winning;
    }

    /// @notice Sends the stake-token surplus, fees and rounding dust, to `_to`. Stakes still
    /// owed to bettors stay in the contract.
    function withdrawToken(address _to) external onlyOwner {
        uint256 surplus = stakeToken.balanceOf(address(this)) - liability;
        require(surplus != 0, NothingToWithdraw());
        require(stakeToken.transfer(_to, surplus), TransferFailed());
        emit TokenWithdrawn(_to, surplus);
    }

    /// @notice The keccak256 of the message the TEE signs.
    function resultDigest(
        uint64 _market,
        uint64 _bets,
        int32 _snowMm,
        int32 _openMeteoMm,
        uint8 _outcome,
        bytes memory _sides
    ) public pure returns (bytes32) {
        bytes32 outcomeHash = keccak256(abi.encode(_bets, _snowMm, _openMeteoMm, _outcome, _sides));
        return keccak256(abi.encode(RESULT_TAG, _market, outcomeHash));
    }

    /// @notice Two bits per bet number, from 1. Bet 1 is the low bits of the first byte.
    function sideAt(bytes memory _sides, uint64 _number) public pure returns (uint8) {
        uint256 i = uint256(_number) - 1;
        return uint8((uint8(_sides[i / 4]) >> ((i % 4) * 2)) & 3);
    }

    struct Pools {
        uint256 yesPool;
        uint256 noPool;
        uint256 invalidStake;
        uint256 obligations;
        uint256 feeOnLosing;
        bool refundAll;
    }

    function _tally(uint64 _market, uint64 _n, bytes memory _sides, uint8 _outcome)
        internal
        view
        returns (Pools memory _pools)
    {
        for (uint64 i = 1; i <= _n; ++i) {
            uint256 amount = bets[_market][i].amount;
            uint8 side = sideAt(_sides, i);
            if (side == SIDE_YES) _pools.yesPool += amount;
            else if (side == SIDE_NO) _pools.noPool += amount;
            else _pools.invalidStake += amount;
        }
        uint256 winning = _outcome == OUTCOME_YES ? _pools.yesPool : _pools.noPool;
        if (winning == 0) {
            _pools.refundAll = true;
            _pools.obligations = _pools.yesPool + _pools.noPool + _pools.invalidStake;
            return _pools;
        }
        uint256 losing = _outcome == OUTCOME_YES ? _pools.noPool : _pools.yesPool;
        _pools.feeOnLosing = (losing * feeBps) / 10_000;
        uint256 distributable = losing - _pools.feeOnLosing;
        _pools.obligations = _pools.invalidStake;
        for (uint64 i = 1; i <= _n; ++i) {
            uint8 side = sideAt(_sides, i);
            if (side != _outcome) continue;
            uint256 amount = bets[_market][i].amount;
            _pools.obligations += amount + (amount * distributable) / winning;
        }
    }

    function _deadlineOpen(Market storage _m) internal view returns (bool) {
        // forge-lint: disable-next-line(block-timestamp)
        return _m.status == Status.Open && block.timestamp > _m.refundAfter;
    }

    function _open(uint64 _market) internal view returns (Market storage _m) {
        _m = markets[_market];
        require(_m.status == Status.Open, MarketNotOpen(_market));
    }

    function _sendTo(address _teeId, bytes32 _opCommand, bytes memory _message) internal returns (bytes32) {
        address[] memory teeIds = new address[](1);
        teeIds[0] = _teeId;
        return _send(teeIds, OP_TYPE_FLAKE, _opCommand, _message);
    }
}
