// SPDX-License-Identifier: MIT
pragma solidity ^0.8.38;

import {Ownable} from
    "@openzeppelin/contracts/access/Ownable.sol";

contract WorkOrderAudit is Ownable {
    enum EventType {
        Created,
        InReview,
        Updated,
        Assigned,
        Started,
        Completed,
        Reopened,
        Closed
    }

    // mappings are key-values stores (like a hash map or dict; O(1) retrieval)
    mapping(address => bool) public authorizedWriters;

    // Prevent the same audit event from being recorded twice.
    mapping(bytes32 => bool) public recordedEventIds;

    // errors trigger state-reverting exceptions that stop execution and revert all changes (transactions are atomic) 
    error UnauthorizedWriter(address writer);
    error InvalidEventId();
    error InvalidWorkOrderId();
    error DuplicateEvent(bytes32 eventId);
    error InvalidEventType(uint8 eventType);

    event WriterAuthorizationUpdated(
        address indexed writer,
        bool authorized
    );

    event WorkOrderEventRecorded(
        bytes32 indexed eventId,
        bytes32 indexed workOrderId,
        uint8 indexed eventType,
        address actor,
        bytes32 payloadHash,
        uint256 timestamp
    );

    constructor(address initialOwner) Ownable(initialOwner) {
        require(initialOwner != address(0), "Invalid owner");
    }

    // _; indicates where code executes (i.e. functions with `external onlyAuthorizedWriter`)
    // modifiers work like middleware
    modifier onlyAuthorizedWriter() {
        if (!authorizedWriters[msg.sender]) {
            revert UnauthorizedWriter(msg.sender);
        }
        _;
    }

    /**
     * @notice Authorize or revoke another writer
     * @param writer EOA address
     * @param authorized Authorization status
     */
    function setWriterAuthorization(address writer, bool authorized) external onlyOwner {
        require(writer != address(0), "Invalid writer");
        authorizedWriters[writer] = authorized;
        emit WriterAuthorizationUpdated(writer, authorized);
    }

    /**
     * @notice Record a work-order lifecycle event
     * @param eventId Unique ID for audit event
     * @param workOrderId Hash ID of work order
     * @param eventType Lifecycle event type
     * @param payloadHash Hash of corresponding off-chain event
     */
    function recordWorkOrderEvent(bytes32 eventId, bytes32 workOrderId, uint8 eventType,bytes32 payloadHash) external onlyAuthorizedWriter {
        if (eventId == bytes32(0)) {
            revert InvalidEventId();
        }

        if (workOrderId == bytes32(0)) {
            revert InvalidWorkOrderId();
        }

        if (eventType > uint8(EventType.Closed)) {
            revert InvalidEventType(eventType);
        }

        if (recordedEventIds[eventId]) {
            revert DuplicateEvent(eventId);
        }

        recordedEventIds[eventId] = true;

        emit WorkOrderEventRecorded(
            eventId,
            workOrderId,
            eventType,
            msg.sender,
            payloadHash,
            block.timestamp
        );
    }
}