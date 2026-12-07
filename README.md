# Kaleido Backend Engineering Challenge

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


## Work Order Status Lifecycle
Work orders are advanced through their lifecycle via status updates from the PATCH API**  
Each work order has an underlying ERC-721 NFT that is owned by the work order's assignee. Initially, the work order belongs to the application itself, but will be transferred to the assignee's wallet once one is designated. Key status transitions are 'submitted' (NFT minting), 'assigned' (transfer of ownership), and 'closed' (burning).
  
 The below diagram gives a rough outline of available status values given a work order's current status.

 ![Status Flow Diagram](/images/status-diagram.png)

**Note that the 'assigned' status value is an exception; work orders must have an `assignee_id` designated to pass the work order and underlying NFT to another user/wallet.

## ERD 
 ![Database Relationship Diagram](/images/erd-diagram.png)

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
