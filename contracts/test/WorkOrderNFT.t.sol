
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.38;

import {Test} from "forge-std/Test.sol";
import {WorkOrderNFT} from "../src/WorkOrderNFT.sol";

contract WorkOrderNFTTest is Test {
    WorkOrderNFT private nft;

    address private owner = makeAddr("owner");
    address private minter = makeAddr("minter");
    address private transferOperator = makeAddr("transferOperator");
    address private burner = makeAddr("burner");

    address private recipient = makeAddr("recipient");
    address private newRecipient = makeAddr("newRecipient");
    address private unauthorized = makeAddr("unauthorized");

    bytes32 private workOrderId = keccak256("work-order-1");

    function setUp() public {
        vm.prank(owner);
        nft = new WorkOrderNFT(owner);

        vm.startPrank(owner);
        nft.setMinterAuthorization(minter, true);
        nft.setTransferOperatorAuthorization(transferOperator, true);
        nft.setBurnerAuthorization(burner, true);
        vm.stopPrank();
    }

    // ---------------------------------------------------------------------
    // Deployment
    // ---------------------------------------------------------------------

    function test_Deployment() public view {
        assertEq(nft.owner(), owner);
        assertEq(nft.name(), "Work Order");
        assertEq(nft.symbol(), "WORK");
        assertEq(nft.nextTokenId(), 1);
    }

    // ---------------------------------------------------------------------
    // Authorization
    // ---------------------------------------------------------------------

    function test_AuthorizationsAreConfigured() public view {
        assertTrue(nft.authorizedMinters(minter));
        assertTrue(nft.authorizedTransferOperators(transferOperator));
        assertTrue(nft.authorizedBurners(burner));
    }

    function test_NonOwnerCannotConfigureMinter() public {
        vm.prank(unauthorized);
        vm.expectRevert();
        nft.setMinterAuthorization(unauthorized, true);
    }

    function test_NonOwnerCannotConfigureTransferOperator() public {
        vm.prank(unauthorized);
        vm.expectRevert();
        nft.setTransferOperatorAuthorization(unauthorized, true);
    }

    function test_NonOwnerCannotConfigureBurner() public {
        vm.prank(unauthorized);
        vm.expectRevert();
        nft.setBurnerAuthorization(unauthorized, true);
    }

    function test_CannotAuthorizeZeroAddress() public {
        vm.startPrank(owner);

        vm.expectRevert(WorkOrderNFT.InvalidMinter.selector);
        nft.setMinterAuthorization(address(0), true);

        vm.expectRevert(WorkOrderNFT.InvalidTransferOperator.selector);
        nft.setTransferOperatorAuthorization(address(0), true);

        vm.expectRevert(WorkOrderNFT.InvalidBurner.selector);
        nft.setBurnerAuthorization(address(0), true);

        vm.stopPrank();
    }

    function test_OwnerCanRevokeAuthorizations() public {
        vm.startPrank(owner);

        nft.setMinterAuthorization(minter, false);
        nft.setTransferOperatorAuthorization(transferOperator, false);
        nft.setBurnerAuthorization(burner, false);

        vm.stopPrank();

        assertFalse(nft.authorizedMinters(minter));
        assertFalse(nft.authorizedTransferOperators(transferOperator));
        assertFalse(nft.authorizedBurners(burner));
    }

    // ---------------------------------------------------------------------
    // Minting
    // ---------------------------------------------------------------------

    function test_AuthorizedMinterCanMint() public {
        vm.prank(minter);
        uint256 tokenId = nft.mintWorkOrder(workOrderId, recipient);

        assertEq(tokenId, 1);
        assertEq(nft.ownerOf(tokenId), recipient);
        assertEq(nft.tokenIdByWorkOrder(workOrderId), tokenId);
        assertEq(nft.workOrderIdByTokenId(tokenId), workOrderId);
        assertEq(nft.nextTokenId(), 2);
    }

    function test_UnauthorizedAccountCannotMint() public {
        vm.prank(unauthorized);
        vm.expectRevert(
            abi.encodeWithSelector(
                WorkOrderNFT.UnauthorizedMinter.selector,
                unauthorized
            )
        );
        nft.mintWorkOrder(workOrderId, recipient);
    }

    function test_CannotMintZeroWorkOrderId() public {
        vm.prank(minter);
        vm.expectRevert(WorkOrderNFT.InvalidWorkOrderId.selector);
        nft.mintWorkOrder(bytes32(0), recipient);
    }

    function test_CannotMintToZeroAddress() public {
        vm.prank(minter);
        vm.expectRevert(WorkOrderNFT.InvalidRecipient.selector);
        nft.mintWorkOrder(workOrderId, address(0));
    }

    function test_CannotMintDuplicateWorkOrder() public {
        vm.prank(minter);
        nft.mintWorkOrder(workOrderId, recipient);

        vm.prank(minter);
        vm.expectRevert(
            abi.encodeWithSelector(
                WorkOrderNFT.DuplicateWorkOrder.selector,
                workOrderId
            )
        );
        nft.mintWorkOrder(workOrderId, newRecipient);
    }

    function test_TokenIdsIncrementAcrossMints() public {
        bytes32 secondWorkOrderId = keccak256("work-order-2");

        vm.startPrank(minter);
        uint256 firstTokenId = nft.mintWorkOrder(workOrderId, recipient);
        uint256 secondTokenId = nft.mintWorkOrder(secondWorkOrderId, newRecipient);
        vm.stopPrank();

        assertEq(firstTokenId, 1);
        assertEq(secondTokenId, 2);
        assertEq(nft.nextTokenId(), 3);
    }

    // ---------------------------------------------------------------------
    // Transfers
    // ---------------------------------------------------------------------

    function test_AuthorizedOperatorCanTransfer() public {
        vm.prank(minter);
        uint256 tokenId = nft.mintWorkOrder(workOrderId, recipient);

        vm.prank(transferOperator);
        nft.transferWorkOrder(tokenId, newRecipient);

        assertEq(nft.ownerOf(tokenId), newRecipient);
    }

    function test_UnauthorizedAccountCannotTransfer() public {
        vm.prank(minter);
        uint256 tokenId = nft.mintWorkOrder(workOrderId, recipient);

        vm.prank(unauthorized);
        vm.expectRevert(
            abi.encodeWithSelector(
                WorkOrderNFT.UnauthorizedTransferOperator.selector,
                unauthorized
            )
        );
        nft.transferWorkOrder(tokenId, newRecipient);
    }

    function test_CannotTransferToZeroAddress() public {
        vm.prank(minter);
        uint256 tokenId = nft.mintWorkOrder(workOrderId, recipient);

        vm.prank(transferOperator);
        vm.expectRevert(WorkOrderNFT.InvalidRecipient.selector);
        nft.transferWorkOrder(tokenId, address(0));
    }

    function test_CannotTransferNonexistentToken() public {
        vm.prank(transferOperator);
        vm.expectRevert();
        nft.transferWorkOrder(999, newRecipient);
    }

    // ---------------------------------------------------------------------
    // Burning
    // ---------------------------------------------------------------------

    function test_AuthorizedBurnerCanBurn() public {
        vm.prank(minter);
        uint256 tokenId = nft.mintWorkOrder(workOrderId, recipient);

        vm.prank(burner);
        nft.burnWorkOrder(tokenId);

        vm.expectRevert();
        nft.ownerOf(tokenId);
    }

    function test_UnauthorizedAccountCannotBurn() public {
        vm.prank(minter);
        uint256 tokenId = nft.mintWorkOrder(workOrderId, recipient);

        vm.prank(unauthorized);
        vm.expectRevert(
            abi.encodeWithSelector(
                WorkOrderNFT.UnauthorizedBurner.selector,
                unauthorized
            )
        );
        nft.burnWorkOrder(tokenId);
    }

    function test_CannotBurnNonexistentToken() public {
        vm.prank(burner);
        vm.expectRevert();
        nft.burnWorkOrder(999);
    }

    function test_BurningPreservesWorkOrderMappings() public {
        vm.prank(minter);
        uint256 tokenId = nft.mintWorkOrder(workOrderId, recipient);

        vm.prank(burner);
        nft.burnWorkOrder(tokenId);

        assertEq(nft.tokenIdByWorkOrder(workOrderId), tokenId);
        assertEq(nft.workOrderIdByTokenId(tokenId), workOrderId);
    }

    function test_CannotRemintWorkOrderAfterBurn() public {
        vm.prank(minter);
        uint256 tokenId = nft.mintWorkOrder(workOrderId, recipient);

        vm.prank(burner);
        nft.burnWorkOrder(tokenId);

        vm.prank(minter);
        vm.expectRevert(
            abi.encodeWithSelector(
                WorkOrderNFT.DuplicateWorkOrder.selector,
                workOrderId
            )
        );
        nft.mintWorkOrder(workOrderId, newRecipient);
    }

    function test_CanTransferThenBurn() public {
        vm.prank(minter);
        uint256 tokenId = nft.mintWorkOrder(workOrderId, recipient);

        vm.prank(transferOperator);
        nft.transferWorkOrder(tokenId, newRecipient);

        assertEq(nft.ownerOf(tokenId), newRecipient);

        vm.prank(burner);
        nft.burnWorkOrder(tokenId);

        vm.expectRevert();
        nft.ownerOf(tokenId);
    }
}
