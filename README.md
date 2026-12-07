# Kaleido Backend Engineering Challenge

## Overview
This Go microservice is meant to function as a work order "track and trace" application, utilizing an ERC721 smart contract to tokenize work orders as NFTs and provide visibility into the status and ownership of any given work order.  

As work orders are created and transition between statuses, two types of events are recorded:  
* NFT events
  * Minting, ownership transfer, burning
* Audit events 
  * Updates to work order fields (i.e. priority, category, status, etc.)

These events are tracked in PostgreSQL and reconciled with Besu node transactions to ensure sync between the blockchain node and the application.

## Interacting with Work Orders

###  Work Order Creation (POST `/api/v1/work-orders`)
Straight-forward; creates a work order, creates audit and NFT events, mints the work order's NFT, and assigns ownership to the application

### Work Order Updates/Assignment (PATCH `/api/v1/work-orders/<id>`)
Once created, work orders transition through a series of [status values](#work-order-status-lifecycle) to represent current state. The `assigned` status triggers ownership transfer of the underlying NFT.

### Work Order Closing (PATCH `/api/v1/work-orders/<id>`, status `closed`)
The `closed` status is the single terminal status of the work order lifecycle. Once a work order reaches this status, the underlying NFT is burned and closing audit/NFT events tracked in PostgreSQL.

## Work Order Status Lifecycle
The below diagram gives a rough outline of available status values given a work order's current status.

 ![Status Flow Diagram](/images/status-diagram.png)

> [!IMPORTANT] The `assigned` status is different from all others in that it cannot be directly defined by passing the status to the PATCH API. To reach this status, the work order must have an `assignee_id` specified in the PATCH request body. If running locally, you can use the GET `/users` API to get a list of valid assignee IDs (there are two configured locally at the moment: one to represent the admin user, and one to represent a maintenance provider). This status triggers ownership transfer in the underlying NFT, and therefore requires a valid UUID from a user mapped to a valid ETH account address.

## ERD 
 ![Database Relationship Diagram](/images/erd-diagram.png)

## Prerequisites
* [Docker with Docker Compose v2.23.1 or later](https://docs.docker.com/compose/install/)
* [Foundry](https://www.getfoundry.sh/introduction/installation)
* OpenZeppelin v5.6.1
  * ``` 
    cd contracts
    forge install OpenZeppelin/openzeppelin-contracts@v5.6.1
    ```
 * [Go v1.27.4](https://go.dev/)
* Bash/Make
* An .env file
  * .env.example is provided, feel free to just copy-paste-rename it to .env

### Build
`make build`

## Local Development
The API's Swagger interface is available at http://localhost:8080/swagger/index.html.

Below are some Make commands that will expedite set-up/teardown.

### Run
`make start`

This command does a lot frankly:  
1. Builds contracts and generates Go bindings
2. Initializes a Besu node
3. Deploys WorkOrder contracts (Audit, NFT)
4. Updates .env file with Audit and NFT contract addresses (`NFT_CONTRACT_ADDR`, `AUDIT_CONTRACT_ADDR`)
5. Authorizes general application account (`OUTBOX_ADDR`) as well as a provider account (`MAINTENANCE_ADDR`)
    - The provider account represents a service provider, i.e. a utility company or contractor  
6. Initializes a PostgreSQL database with 2 seeded users, which each map to the app and provider accounts
7. Regenerates Swagger docs
8. Initializes the Go API and the transactional outbox & indexers

### Stop
`make stop`

### Testing
`make test`
