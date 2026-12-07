// SPDX-License-Identifier: MIT
pragma solidity ^0.8.38;

import {Script, console2} from "forge-std/Script.sol";
import {WorkOrderAudit} from "../src/WorkOrderAudit.sol";
import {WorkOrderNFT} from "../src/WorkOrderNFT.sol";

contract DeployWorkOrder is Script {
    function run() external {
        uint256 deployerPrivateKey = vm.envUint("DEPLOYER_PRIVATE_KEY");
        address deployer = vm.addr(deployerPrivateKey);
        address worker = vm.envAddress("OUTBOX_ADDR");
        address serviceProvider = vm.envAddress("MAINTENANCE_ADDR");

        require(worker != address(0), "Invalid worker address");

        vm.startBroadcast(deployerPrivateKey);

        WorkOrderAudit audit = new WorkOrderAudit(deployer);

        audit.setWriterAuthorization(worker, true);

        console2.log("WorkOrderAudit deployed at:", address(audit));
        console2.log("Contract owner:", deployer);
        console2.log("Authorized app worker:", worker);

        WorkOrderNFT nft = new WorkOrderNFT(deployer);


        nft.setMinterAuthorization(worker, true);
        nft.setTransferOperatorAuthorization(worker, true);
        nft.setTransferOperatorAuthorization(serviceProvider, true);
        nft.setBurnerAuthorization(worker, true);

        vm.stopBroadcast();

        console2.log("WorkOrderNFT deployed at:", address(nft));
        console2.log("Contract owner:", deployer);
        console2.log("Authorized app worker:", worker);
        console2.log("Authorized service provider:", serviceProvider);
    }
}