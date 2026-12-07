// SPDX-License-Identifier: MIT
pragma solidity ^0.8.38;

import {Test} from "forge-std/Test.sol";
import {WorkOrderAudit} from "../src/WorkOrderAudit.sol";

contract WorkOrderAuditTest is Test {
    WorkOrderAudit audit;

    address owner = address(this);
    address writer = address(0xBEEF);
    address unauthorized = address(0xBAD);

    bytes32 eventId = keccak256("event-001");
    bytes32 workOrderId = keccak256("work-order-001");
    bytes32 payloadHash = keccak256("heating failure");

    function setUp() public {
        audit = new WorkOrderAudit(owner);
        audit.setWriterAuthorization(writer, true);
    }

    function testOwnerCanAuthorizeWriter() public view {
        assertTrue(audit.authorizedWriters(writer));
    }

    function testOwnerCanRevokeWriter() public {
        audit.setWriterAuthorization(writer, false);
        assertFalse(audit.authorizedWriters(writer));
    }

    function testEmitsWriterAuthorizationUpdated() public {
        address newWriter = address(0xCAFE);

        vm.expectEmit(true, false, false, true, address(audit));

        emit WorkOrderAudit.WriterAuthorizationUpdated(
            newWriter,
            true
        );

        audit.setWriterAuthorization(newWriter, true);
    }

    function testAuthorizedWriterCanRecordEvent() public {
        vm.prank(writer);

        audit.recordWorkOrderEvent(
            eventId,
            workOrderId,
            0,
            payloadHash
        );

        assertTrue(audit.recordedEventIds(eventId));
    }

    function testUnauthorizedWriterCannotRecordEvent() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                WorkOrderAudit.UnauthorizedWriter.selector,
                unauthorized
            )
        );

        vm.prank(unauthorized);

        audit.recordWorkOrderEvent(
            eventId,
            workOrderId,
            0,
            payloadHash
        );
    }

    function testCannotRecordDuplicateEvent() public {
        vm.prank(writer);

        audit.recordWorkOrderEvent(
            eventId,
            workOrderId,
            0,
            payloadHash
        );

        vm.expectRevert(
            abi.encodeWithSelector(
                WorkOrderAudit.DuplicateEvent.selector,
                eventId
            )
        );

        vm.prank(writer);

        audit.recordWorkOrderEvent(
            eventId,
            workOrderId,
            0,
            payloadHash
        );
    }

    function testCannotRecordZeroEventId() public {
        vm.expectRevert(
            WorkOrderAudit.InvalidEventId.selector
        );

        vm.prank(writer);

        audit.recordWorkOrderEvent(
            bytes32(0),
            workOrderId,
            0,
            payloadHash
        );
    }

    function testCannotRecordInvalidEventType() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                WorkOrderAudit.InvalidEventType.selector,
                uint8(7)
            )
        );

        vm.prank(writer);

        audit.recordWorkOrderEvent(
            eventId,
            workOrderId,
            7,
            payloadHash
        );
    }

    function testEmitsWorkOrderEvent() public {
        vm.expectEmit(true, true, true, true, address(audit));

        emit WorkOrderAudit.WorkOrderEventRecorded(
            eventId,
            workOrderId,
            0,
            writer,
            payloadHash,
            block.timestamp
        );

        vm.prank(writer);

        audit.recordWorkOrderEvent(
            eventId,
            workOrderId,
            0,
            payloadHash
        );
    }
}