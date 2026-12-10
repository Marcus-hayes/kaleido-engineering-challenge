// SPDX-License-Identifier: MIT
pragma solidity ^0.8.38;

import {ERC721} from "@openzeppelin/contracts/token/ERC721/ERC721.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

contract WorkOrderNFT is ERC721, Ownable, ReentrancyGuard {

    mapping(address => bool) public authorizedMinters;
    mapping(address => bool) public authorizedTransferOperators;
    mapping(address => bool) public authorizedBurners;

    // Work order UUID hash => NFT token ID.
    mapping(bytes32 => uint256) public tokenIdByWorkOrder;

    // NFT token ID => work order UUID hash.
    mapping(uint256 => bytes32) public workOrderIdByTokenId;

    // Start at 1, 0 will be "not minted".
    uint256 public nextTokenId = 1;

    error UnauthorizedMinter(address minter);
    error UnauthorizedTransferOperator(address transferOperator);
    error UnauthorizedBurner(address burner);
    error InvalidWorkOrderId();
    error InvalidRecipient();
    error DuplicateWorkOrder(bytes32 workOrderId);
    error InvalidMinter();
    error InvalidTransferOperator();
    error InvalidBurner();

    event MinterAuthorizationUpdated(address indexed minter, bool authorized);
    event TransferOperatorAuthorizationUpdated(address indexed operator, bool authorized);
    event BurnerAuthorizationUpdated(address indexed burner, bool authorized);

    event WorkOrderNFTMinted(
        bytes32 indexed workOrderId,
        uint256 indexed tokenId,
        address indexed recipient
    );

    constructor(address initialOwner) ERC721("Work Order", "WORK") Ownable(initialOwner) {
        if (initialOwner == address(0)) {
            revert InvalidRecipient();
        }
    }

    modifier onlyAuthorizedMinter() {
        if (!authorizedMinters[msg.sender]) {
            revert UnauthorizedMinter(msg.sender);
        }
        _;
    }

    modifier onlyAuthorizedTransferOperators() {
        if (!authorizedTransferOperators[msg.sender]) {
            revert UnauthorizedTransferOperator(msg.sender);
        }
        _;
    }

    modifier onlyAuthorizedBurners() {
        if (!authorizedBurners[msg.sender]) {
            revert UnauthorizedBurner(msg.sender);
        }
        _;
    }

    function setMinterAuthorization(address minter, bool authorized) external onlyOwner {
        if (minter == address(0)) {
            revert InvalidMinter();
        }
        authorizedMinters[minter] = authorized;
        emit MinterAuthorizationUpdated(minter, authorized);
    }

    function setTransferOperatorAuthorization(address operator, bool authorized) external onlyOwner {
        if (operator == address(0)) {
            revert InvalidTransferOperator();
        }
        authorizedTransferOperators[operator] = authorized;
        emit TransferOperatorAuthorizationUpdated(operator, authorized);
    }

    function setBurnerAuthorization(address operator, bool authorized) external onlyOwner {
        if (operator == address(0)) {
            revert InvalidBurner();
        }
        authorizedBurners[operator] = authorized;
        emit BurnerAuthorizationUpdated(operator, authorized);
    }

    function mintWorkOrder(bytes32 workOrderId, address recipient) external nonReentrant onlyAuthorizedMinter returns (uint256) {
        if (workOrderId == bytes32(0)) {
            revert InvalidWorkOrderId();
        }

        if (recipient == address(0)) {
            revert InvalidRecipient();
        }

        if (tokenIdByWorkOrder[workOrderId] != 0) {
            revert DuplicateWorkOrder(workOrderId);
        }

        uint256 tokenId = nextTokenId++;

        tokenIdByWorkOrder[workOrderId] = tokenId;
        workOrderIdByTokenId[tokenId] = workOrderId;

        emit WorkOrderNFTMinted(
            workOrderId,
            tokenId,
            recipient
        );

        _safeMint(recipient, tokenId);

        return tokenId;
    }

    function transferWorkOrder(uint256 tokenId, address recipient) external onlyAuthorizedTransferOperators {
        if (recipient == address(0)) {
            revert InvalidRecipient();
        }
        address currentOwner = ownerOf(tokenId);
        // Where's the event?

        _transfer(currentOwner, recipient, tokenId);
    }

    function burnWorkOrder(uint256 tokenId) external onlyAuthorizedBurners {
        // Where's the event?
        ownerOf(tokenId);
        _burn(tokenId);
    }
}