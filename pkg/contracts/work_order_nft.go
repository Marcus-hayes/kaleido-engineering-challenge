// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
	_ = time.Tick
	_ = context.Background
)

// WorkOrderNFTMetaData contains all meta data concerning the WorkOrderNFT contract.
var WorkOrderNFTMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"initialOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"approve\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"authorizedBurners\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"authorizedMinters\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"authorizedTransferOperators\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"balanceOf\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"burnWorkOrder\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getApproved\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isApprovedForAll\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"mintWorkOrder\",\"inputs\":[{\"name\":\"workOrderId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"name\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"nextTokenId\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ownerOf\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"safeTransferFrom\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"safeTransferFrom\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setApprovalForAll\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"approved\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setBurnerAuthorization\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"authorized\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMinterAuthorization\",\"inputs\":[{\"name\":\"minter\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"authorized\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setTransferOperatorAuthorization\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"authorized\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"symbol\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"tokenIdByWorkOrder\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"tokenURI\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transferFrom\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferWorkOrder\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"workOrderIdByTokenId\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"Approval\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"approved\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ApprovalForAll\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"operator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"approved\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"BurnerAuthorizationUpdated\",\"inputs\":[{\"name\":\"burner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"authorized\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MinterAuthorizationUpdated\",\"inputs\":[{\"name\":\"minter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"authorized\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"TransferOperatorAuthorizationUpdated\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"authorized\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"WorkOrderNFTMinted\",\"inputs\":[{\"name\":\"workOrderId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"recipient\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"DuplicateWorkOrder\",\"inputs\":[{\"name\":\"workOrderId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"ERC721IncorrectOwner\",\"inputs\":[{\"name\":\"sender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC721InsufficientApproval\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ERC721InvalidApprover\",\"inputs\":[{\"name\":\"approver\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC721InvalidOperator\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC721InvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC721InvalidReceiver\",\"inputs\":[{\"name\":\"receiver\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC721InvalidSender\",\"inputs\":[{\"name\":\"sender\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC721NonexistentToken\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InvalidBurner\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidMinter\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRecipient\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidTransferOperator\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidWorkOrderId\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ReentrancyGuardReentrantCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UnauthorizedBurner\",\"inputs\":[{\"name\":\"burner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"UnauthorizedMinter\",\"inputs\":[{\"name\":\"minter\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"UnauthorizedTransferOperator\",\"inputs\":[{\"name\":\"transferOperator\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
}

// WorkOrderNFTABI is the input ABI used to generate the binding from.
// Deprecated: Use WorkOrderNFTMetaData.ABI instead.
var WorkOrderNFTABI = WorkOrderNFTMetaData.ABI

// WorkOrderNFT is an auto generated Go binding around an Ethereum contract.
type WorkOrderNFT struct {
	WorkOrderNFTCaller     // Read-only binding to the contract
	WorkOrderNFTTransactor // Write-only binding to the contract
	WorkOrderNFTFilterer   // Log filterer for contract events
}

// WorkOrderNFTCaller is an auto generated read-only Go binding around an Ethereum contract.
type WorkOrderNFTCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WorkOrderNFTTransactor is an auto generated write-only Go binding around an Ethereum contract.
type WorkOrderNFTTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WorkOrderNFTFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type WorkOrderNFTFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WorkOrderNFTSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type WorkOrderNFTSession struct {
	Contract     *WorkOrderNFT     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// WorkOrderNFTCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type WorkOrderNFTCallerSession struct {
	Contract *WorkOrderNFTCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// WorkOrderNFTTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type WorkOrderNFTTransactorSession struct {
	Contract     *WorkOrderNFTTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// WorkOrderNFTRaw is an auto generated low-level Go binding around an Ethereum contract.
type WorkOrderNFTRaw struct {
	Contract *WorkOrderNFT // Generic contract binding to access the raw methods on
}

// WorkOrderNFTCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type WorkOrderNFTCallerRaw struct {
	Contract *WorkOrderNFTCaller // Generic read-only contract binding to access the raw methods on
}

// WorkOrderNFTTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type WorkOrderNFTTransactorRaw struct {
	Contract *WorkOrderNFTTransactor // Generic write-only contract binding to access the raw methods on
}

// NewWorkOrderNFT creates a new instance of WorkOrderNFT, bound to a specific deployed contract.
func NewWorkOrderNFT(address common.Address, backend bind.ContractBackend) (*WorkOrderNFT, error) {
	contract, err := bindWorkOrderNFT(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFT{WorkOrderNFTCaller: WorkOrderNFTCaller{contract: contract}, WorkOrderNFTTransactor: WorkOrderNFTTransactor{contract: contract}, WorkOrderNFTFilterer: WorkOrderNFTFilterer{contract: contract}}, nil
}

// NewWorkOrderNFTCaller creates a new read-only instance of WorkOrderNFT, bound to a specific deployed contract.
func NewWorkOrderNFTCaller(address common.Address, caller bind.ContractCaller) (*WorkOrderNFTCaller, error) {
	contract, err := bindWorkOrderNFT(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTCaller{contract: contract}, nil
}

// NewWorkOrderNFTTransactor creates a new write-only instance of WorkOrderNFT, bound to a specific deployed contract.
func NewWorkOrderNFTTransactor(address common.Address, transactor bind.ContractTransactor) (*WorkOrderNFTTransactor, error) {
	contract, err := bindWorkOrderNFT(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTTransactor{contract: contract}, nil
}

// NewWorkOrderNFTFilterer creates a new log filterer instance of WorkOrderNFT, bound to a specific deployed contract.
func NewWorkOrderNFTFilterer(address common.Address, filterer bind.ContractFilterer) (*WorkOrderNFTFilterer, error) {
	contract, err := bindWorkOrderNFT(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTFilterer{contract: contract}, nil
}

// bindWorkOrderNFT binds a generic wrapper to an already deployed contract.
func bindWorkOrderNFT(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := WorkOrderNFTMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WorkOrderNFT *WorkOrderNFTRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WorkOrderNFT.Contract.WorkOrderNFTCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WorkOrderNFT *WorkOrderNFTRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.WorkOrderNFTTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WorkOrderNFT *WorkOrderNFTRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.WorkOrderNFTTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WorkOrderNFT *WorkOrderNFTCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WorkOrderNFT.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WorkOrderNFT *WorkOrderNFTTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WorkOrderNFT *WorkOrderNFTTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.contract.Transact(opts, method, params...)
}

// AuthorizedBurners is a free data retrieval call binding the contract method 0xec0cdf62.
//
// Solidity: function authorizedBurners(address ) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTCaller) AuthorizedBurners(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "authorizedBurners", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// AuthorizedBurners is a free data retrieval call binding the contract method 0xec0cdf62.
//
// Solidity: function authorizedBurners(address ) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTSession) AuthorizedBurners(arg0 common.Address) (bool, error) {
	return _WorkOrderNFT.Contract.AuthorizedBurners(&_WorkOrderNFT.CallOpts, arg0)
}

// AuthorizedBurners is a free data retrieval call binding the contract method 0xec0cdf62.
//
// Solidity: function authorizedBurners(address ) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) AuthorizedBurners(arg0 common.Address) (bool, error) {
	return _WorkOrderNFT.Contract.AuthorizedBurners(&_WorkOrderNFT.CallOpts, arg0)
}

// AuthorizedMinters is a free data retrieval call binding the contract method 0xaa2fe91b.
//
// Solidity: function authorizedMinters(address ) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTCaller) AuthorizedMinters(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "authorizedMinters", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// AuthorizedMinters is a free data retrieval call binding the contract method 0xaa2fe91b.
//
// Solidity: function authorizedMinters(address ) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTSession) AuthorizedMinters(arg0 common.Address) (bool, error) {
	return _WorkOrderNFT.Contract.AuthorizedMinters(&_WorkOrderNFT.CallOpts, arg0)
}

// AuthorizedMinters is a free data retrieval call binding the contract method 0xaa2fe91b.
//
// Solidity: function authorizedMinters(address ) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) AuthorizedMinters(arg0 common.Address) (bool, error) {
	return _WorkOrderNFT.Contract.AuthorizedMinters(&_WorkOrderNFT.CallOpts, arg0)
}

// AuthorizedTransferOperators is a free data retrieval call binding the contract method 0x07b99719.
//
// Solidity: function authorizedTransferOperators(address ) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTCaller) AuthorizedTransferOperators(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "authorizedTransferOperators", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// AuthorizedTransferOperators is a free data retrieval call binding the contract method 0x07b99719.
//
// Solidity: function authorizedTransferOperators(address ) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTSession) AuthorizedTransferOperators(arg0 common.Address) (bool, error) {
	return _WorkOrderNFT.Contract.AuthorizedTransferOperators(&_WorkOrderNFT.CallOpts, arg0)
}

// AuthorizedTransferOperators is a free data retrieval call binding the contract method 0x07b99719.
//
// Solidity: function authorizedTransferOperators(address ) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) AuthorizedTransferOperators(arg0 common.Address) (bool, error) {
	return _WorkOrderNFT.Contract.AuthorizedTransferOperators(&_WorkOrderNFT.CallOpts, arg0)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTCaller) BalanceOf(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "balanceOf", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _WorkOrderNFT.Contract.BalanceOf(&_WorkOrderNFT.CallOpts, owner)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _WorkOrderNFT.Contract.BalanceOf(&_WorkOrderNFT.CallOpts, owner)
}

// GetApproved is a free data retrieval call binding the contract method 0x081812fc.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (_WorkOrderNFT *WorkOrderNFTCaller) GetApproved(opts *bind.CallOpts, tokenId *big.Int) (common.Address, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "getApproved", tokenId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetApproved is a free data retrieval call binding the contract method 0x081812fc.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (_WorkOrderNFT *WorkOrderNFTSession) GetApproved(tokenId *big.Int) (common.Address, error) {
	return _WorkOrderNFT.Contract.GetApproved(&_WorkOrderNFT.CallOpts, tokenId)
}

// GetApproved is a free data retrieval call binding the contract method 0x081812fc.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) GetApproved(tokenId *big.Int) (common.Address, error) {
	return _WorkOrderNFT.Contract.GetApproved(&_WorkOrderNFT.CallOpts, tokenId)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTCaller) IsApprovedForAll(opts *bind.CallOpts, owner common.Address, operator common.Address) (bool, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "isApprovedForAll", owner, operator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTSession) IsApprovedForAll(owner common.Address, operator common.Address) (bool, error) {
	return _WorkOrderNFT.Contract.IsApprovedForAll(&_WorkOrderNFT.CallOpts, owner, operator)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) IsApprovedForAll(owner common.Address, operator common.Address) (bool, error) {
	return _WorkOrderNFT.Contract.IsApprovedForAll(&_WorkOrderNFT.CallOpts, owner, operator)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_WorkOrderNFT *WorkOrderNFTCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_WorkOrderNFT *WorkOrderNFTSession) Name() (string, error) {
	return _WorkOrderNFT.Contract.Name(&_WorkOrderNFT.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) Name() (string, error) {
	return _WorkOrderNFT.Contract.Name(&_WorkOrderNFT.CallOpts)
}

// NextTokenId is a free data retrieval call binding the contract method 0x75794a3c.
//
// Solidity: function nextTokenId() view returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTCaller) NextTokenId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "nextTokenId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NextTokenId is a free data retrieval call binding the contract method 0x75794a3c.
//
// Solidity: function nextTokenId() view returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTSession) NextTokenId() (*big.Int, error) {
	return _WorkOrderNFT.Contract.NextTokenId(&_WorkOrderNFT.CallOpts)
}

// NextTokenId is a free data retrieval call binding the contract method 0x75794a3c.
//
// Solidity: function nextTokenId() view returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) NextTokenId() (*big.Int, error) {
	return _WorkOrderNFT.Contract.NextTokenId(&_WorkOrderNFT.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WorkOrderNFT *WorkOrderNFTCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WorkOrderNFT *WorkOrderNFTSession) Owner() (common.Address, error) {
	return _WorkOrderNFT.Contract.Owner(&_WorkOrderNFT.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) Owner() (common.Address, error) {
	return _WorkOrderNFT.Contract.Owner(&_WorkOrderNFT.CallOpts)
}

// OwnerOf is a free data retrieval call binding the contract method 0x6352211e.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (_WorkOrderNFT *WorkOrderNFTCaller) OwnerOf(opts *bind.CallOpts, tokenId *big.Int) (common.Address, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "ownerOf", tokenId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OwnerOf is a free data retrieval call binding the contract method 0x6352211e.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (_WorkOrderNFT *WorkOrderNFTSession) OwnerOf(tokenId *big.Int) (common.Address, error) {
	return _WorkOrderNFT.Contract.OwnerOf(&_WorkOrderNFT.CallOpts, tokenId)
}

// OwnerOf is a free data retrieval call binding the contract method 0x6352211e.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) OwnerOf(tokenId *big.Int) (common.Address, error) {
	return _WorkOrderNFT.Contract.OwnerOf(&_WorkOrderNFT.CallOpts, tokenId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _WorkOrderNFT.Contract.SupportsInterface(&_WorkOrderNFT.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _WorkOrderNFT.Contract.SupportsInterface(&_WorkOrderNFT.CallOpts, interfaceId)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_WorkOrderNFT *WorkOrderNFTCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_WorkOrderNFT *WorkOrderNFTSession) Symbol() (string, error) {
	return _WorkOrderNFT.Contract.Symbol(&_WorkOrderNFT.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) Symbol() (string, error) {
	return _WorkOrderNFT.Contract.Symbol(&_WorkOrderNFT.CallOpts)
}

// TokenIdByWorkOrder is a free data retrieval call binding the contract method 0x6dfd465b.
//
// Solidity: function tokenIdByWorkOrder(bytes32 ) view returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTCaller) TokenIdByWorkOrder(opts *bind.CallOpts, arg0 [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "tokenIdByWorkOrder", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenIdByWorkOrder is a free data retrieval call binding the contract method 0x6dfd465b.
//
// Solidity: function tokenIdByWorkOrder(bytes32 ) view returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTSession) TokenIdByWorkOrder(arg0 [32]byte) (*big.Int, error) {
	return _WorkOrderNFT.Contract.TokenIdByWorkOrder(&_WorkOrderNFT.CallOpts, arg0)
}

// TokenIdByWorkOrder is a free data retrieval call binding the contract method 0x6dfd465b.
//
// Solidity: function tokenIdByWorkOrder(bytes32 ) view returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) TokenIdByWorkOrder(arg0 [32]byte) (*big.Int, error) {
	return _WorkOrderNFT.Contract.TokenIdByWorkOrder(&_WorkOrderNFT.CallOpts, arg0)
}

// TokenURI is a free data retrieval call binding the contract method 0xc87b56dd.
//
// Solidity: function tokenURI(uint256 tokenId) view returns(string)
func (_WorkOrderNFT *WorkOrderNFTCaller) TokenURI(opts *bind.CallOpts, tokenId *big.Int) (string, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "tokenURI", tokenId)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// TokenURI is a free data retrieval call binding the contract method 0xc87b56dd.
//
// Solidity: function tokenURI(uint256 tokenId) view returns(string)
func (_WorkOrderNFT *WorkOrderNFTSession) TokenURI(tokenId *big.Int) (string, error) {
	return _WorkOrderNFT.Contract.TokenURI(&_WorkOrderNFT.CallOpts, tokenId)
}

// TokenURI is a free data retrieval call binding the contract method 0xc87b56dd.
//
// Solidity: function tokenURI(uint256 tokenId) view returns(string)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) TokenURI(tokenId *big.Int) (string, error) {
	return _WorkOrderNFT.Contract.TokenURI(&_WorkOrderNFT.CallOpts, tokenId)
}

// WorkOrderIdByTokenId is a free data retrieval call binding the contract method 0xbfc50f80.
//
// Solidity: function workOrderIdByTokenId(uint256 ) view returns(bytes32)
func (_WorkOrderNFT *WorkOrderNFTCaller) WorkOrderIdByTokenId(opts *bind.CallOpts, arg0 *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _WorkOrderNFT.contract.Call(opts, &out, "workOrderIdByTokenId", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// WorkOrderIdByTokenId is a free data retrieval call binding the contract method 0xbfc50f80.
//
// Solidity: function workOrderIdByTokenId(uint256 ) view returns(bytes32)
func (_WorkOrderNFT *WorkOrderNFTSession) WorkOrderIdByTokenId(arg0 *big.Int) ([32]byte, error) {
	return _WorkOrderNFT.Contract.WorkOrderIdByTokenId(&_WorkOrderNFT.CallOpts, arg0)
}

// WorkOrderIdByTokenId is a free data retrieval call binding the contract method 0xbfc50f80.
//
// Solidity: function workOrderIdByTokenId(uint256 ) view returns(bytes32)
func (_WorkOrderNFT *WorkOrderNFTCallerSession) WorkOrderIdByTokenId(arg0 *big.Int) ([32]byte, error) {
	return _WorkOrderNFT.Contract.WorkOrderIdByTokenId(&_WorkOrderNFT.CallOpts, arg0)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) Approve(opts *bind.TransactOpts, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "approve", to, tokenId)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) Approve(to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.Approve(&_WorkOrderNFT.TransactOpts, to, tokenId)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) Approve(to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.Approve(&_WorkOrderNFT.TransactOpts, to, tokenId)
}

// BurnWorkOrder is a paid mutator transaction binding the contract method 0x1f35b0b8.
//
// Solidity: function burnWorkOrder(uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) BurnWorkOrder(opts *bind.TransactOpts, tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "burnWorkOrder", tokenId)
}

// BurnWorkOrder is a paid mutator transaction binding the contract method 0x1f35b0b8.
//
// Solidity: function burnWorkOrder(uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) BurnWorkOrder(tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.BurnWorkOrder(&_WorkOrderNFT.TransactOpts, tokenId)
}

// BurnWorkOrder is a paid mutator transaction binding the contract method 0x1f35b0b8.
//
// Solidity: function burnWorkOrder(uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) BurnWorkOrder(tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.BurnWorkOrder(&_WorkOrderNFT.TransactOpts, tokenId)
}

// MintWorkOrder is a paid mutator transaction binding the contract method 0x1f7ffcdd.
//
// Solidity: function mintWorkOrder(bytes32 workOrderId, address recipient) returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTTransactor) MintWorkOrder(opts *bind.TransactOpts, workOrderId [32]byte, recipient common.Address) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "mintWorkOrder", workOrderId, recipient)
}

// MintWorkOrder is a paid mutator transaction binding the contract method 0x1f7ffcdd.
//
// Solidity: function mintWorkOrder(bytes32 workOrderId, address recipient) returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTSession) MintWorkOrder(workOrderId [32]byte, recipient common.Address) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.MintWorkOrder(&_WorkOrderNFT.TransactOpts, workOrderId, recipient)
}

// MintWorkOrder is a paid mutator transaction binding the contract method 0x1f7ffcdd.
//
// Solidity: function mintWorkOrder(bytes32 workOrderId, address recipient) returns(uint256)
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) MintWorkOrder(workOrderId [32]byte, recipient common.Address) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.MintWorkOrder(&_WorkOrderNFT.TransactOpts, workOrderId, recipient)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WorkOrderNFT *WorkOrderNFTSession) RenounceOwnership() (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.RenounceOwnership(&_WorkOrderNFT.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.RenounceOwnership(&_WorkOrderNFT.TransactOpts)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x42842e0e.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) SafeTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "safeTransferFrom", from, to, tokenId)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x42842e0e.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) SafeTransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SafeTransferFrom(&_WorkOrderNFT.TransactOpts, from, to, tokenId)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x42842e0e.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) SafeTransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SafeTransferFrom(&_WorkOrderNFT.TransactOpts, from, to, tokenId)
}

// SafeTransferFrom0 is a paid mutator transaction binding the contract method 0xb88d4fde.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes data) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) SafeTransferFrom0(opts *bind.TransactOpts, from common.Address, to common.Address, tokenId *big.Int, data []byte) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "safeTransferFrom0", from, to, tokenId, data)
}

// SafeTransferFrom0 is a paid mutator transaction binding the contract method 0xb88d4fde.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes data) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) SafeTransferFrom0(from common.Address, to common.Address, tokenId *big.Int, data []byte) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SafeTransferFrom0(&_WorkOrderNFT.TransactOpts, from, to, tokenId, data)
}

// SafeTransferFrom0 is a paid mutator transaction binding the contract method 0xb88d4fde.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes data) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) SafeTransferFrom0(from common.Address, to common.Address, tokenId *big.Int, data []byte) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SafeTransferFrom0(&_WorkOrderNFT.TransactOpts, from, to, tokenId, data)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) SetApprovalForAll(opts *bind.TransactOpts, operator common.Address, approved bool) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "setApprovalForAll", operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SetApprovalForAll(&_WorkOrderNFT.TransactOpts, operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SetApprovalForAll(&_WorkOrderNFT.TransactOpts, operator, approved)
}

// SetBurnerAuthorization is a paid mutator transaction binding the contract method 0x98f6d7b5.
//
// Solidity: function setBurnerAuthorization(address operator, bool authorized) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) SetBurnerAuthorization(opts *bind.TransactOpts, operator common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "setBurnerAuthorization", operator, authorized)
}

// SetBurnerAuthorization is a paid mutator transaction binding the contract method 0x98f6d7b5.
//
// Solidity: function setBurnerAuthorization(address operator, bool authorized) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) SetBurnerAuthorization(operator common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SetBurnerAuthorization(&_WorkOrderNFT.TransactOpts, operator, authorized)
}

// SetBurnerAuthorization is a paid mutator transaction binding the contract method 0x98f6d7b5.
//
// Solidity: function setBurnerAuthorization(address operator, bool authorized) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) SetBurnerAuthorization(operator common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SetBurnerAuthorization(&_WorkOrderNFT.TransactOpts, operator, authorized)
}

// SetMinterAuthorization is a paid mutator transaction binding the contract method 0x378c2b86.
//
// Solidity: function setMinterAuthorization(address minter, bool authorized) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) SetMinterAuthorization(opts *bind.TransactOpts, minter common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "setMinterAuthorization", minter, authorized)
}

// SetMinterAuthorization is a paid mutator transaction binding the contract method 0x378c2b86.
//
// Solidity: function setMinterAuthorization(address minter, bool authorized) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) SetMinterAuthorization(minter common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SetMinterAuthorization(&_WorkOrderNFT.TransactOpts, minter, authorized)
}

// SetMinterAuthorization is a paid mutator transaction binding the contract method 0x378c2b86.
//
// Solidity: function setMinterAuthorization(address minter, bool authorized) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) SetMinterAuthorization(minter common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SetMinterAuthorization(&_WorkOrderNFT.TransactOpts, minter, authorized)
}

// SetTransferOperatorAuthorization is a paid mutator transaction binding the contract method 0x6d780d37.
//
// Solidity: function setTransferOperatorAuthorization(address operator, bool authorized) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) SetTransferOperatorAuthorization(opts *bind.TransactOpts, operator common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "setTransferOperatorAuthorization", operator, authorized)
}

// SetTransferOperatorAuthorization is a paid mutator transaction binding the contract method 0x6d780d37.
//
// Solidity: function setTransferOperatorAuthorization(address operator, bool authorized) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) SetTransferOperatorAuthorization(operator common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SetTransferOperatorAuthorization(&_WorkOrderNFT.TransactOpts, operator, authorized)
}

// SetTransferOperatorAuthorization is a paid mutator transaction binding the contract method 0x6d780d37.
//
// Solidity: function setTransferOperatorAuthorization(address operator, bool authorized) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) SetTransferOperatorAuthorization(operator common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.SetTransferOperatorAuthorization(&_WorkOrderNFT.TransactOpts, operator, authorized)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "transferFrom", from, to, tokenId)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) TransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.TransferFrom(&_WorkOrderNFT.TransactOpts, from, to, tokenId)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) TransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.TransferFrom(&_WorkOrderNFT.TransactOpts, from, to, tokenId)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.TransferOwnership(&_WorkOrderNFT.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.TransferOwnership(&_WorkOrderNFT.TransactOpts, newOwner)
}

// TransferWorkOrder is a paid mutator transaction binding the contract method 0x6ee5b376.
//
// Solidity: function transferWorkOrder(uint256 tokenId, address recipient) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactor) TransferWorkOrder(opts *bind.TransactOpts, tokenId *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _WorkOrderNFT.contract.Transact(opts, "transferWorkOrder", tokenId, recipient)
}

// TransferWorkOrder is a paid mutator transaction binding the contract method 0x6ee5b376.
//
// Solidity: function transferWorkOrder(uint256 tokenId, address recipient) returns()
func (_WorkOrderNFT *WorkOrderNFTSession) TransferWorkOrder(tokenId *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.TransferWorkOrder(&_WorkOrderNFT.TransactOpts, tokenId, recipient)
}

// TransferWorkOrder is a paid mutator transaction binding the contract method 0x6ee5b376.
//
// Solidity: function transferWorkOrder(uint256 tokenId, address recipient) returns()
func (_WorkOrderNFT *WorkOrderNFTTransactorSession) TransferWorkOrder(tokenId *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _WorkOrderNFT.Contract.TransferWorkOrder(&_WorkOrderNFT.TransactOpts, tokenId, recipient)
}

// WorkOrderNFTApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the WorkOrderNFT contract.
type WorkOrderNFTApprovalIterator struct {
	Event *WorkOrderNFTApproval // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WorkOrderNFTApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderNFTApproval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WorkOrderNFTApproval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WorkOrderNFTApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderNFTApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderNFTApproval represents a Approval event raised by the WorkOrderNFT contract.
type WorkOrderNFTApproval struct {
	Owner    common.Address
	Approved common.Address
	TokenId  *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (_WorkOrderNFT *WorkOrderNFTFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, approved []common.Address, tokenId []*big.Int) (*WorkOrderNFTApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var approvedRule []interface{}
	for _, approvedItem := range approved {
		approvedRule = append(approvedRule, approvedItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.FilterLogs(opts, "Approval", ownerRule, approvedRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTApprovalIterator{contract: _WorkOrderNFT.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (_WorkOrderNFT *WorkOrderNFTFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *WorkOrderNFTApproval, owner []common.Address, approved []common.Address, tokenId []*big.Int) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var approvedRule []interface{}
	for _, approvedItem := range approved {
		approvedRule = append(approvedRule, approvedItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.WatchLogs(opts, "Approval", ownerRule, approvedRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderNFTApproval)
				if err := _WorkOrderNFT.contract.UnpackLog(event, "Approval", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (_WorkOrderNFT *WorkOrderNFTFilterer) ParseApproval(log types.Log) (*WorkOrderNFTApproval, error) {
	event := new(WorkOrderNFTApproval)
	if err := _WorkOrderNFT.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WorkOrderNFTApprovalForAllIterator is returned from FilterApprovalForAll and is used to iterate over the raw logs and unpacked data for ApprovalForAll events raised by the WorkOrderNFT contract.
type WorkOrderNFTApprovalForAllIterator struct {
	Event *WorkOrderNFTApprovalForAll // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WorkOrderNFTApprovalForAllIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderNFTApprovalForAll)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WorkOrderNFTApprovalForAll)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WorkOrderNFTApprovalForAllIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderNFTApprovalForAllIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderNFTApprovalForAll represents a ApprovalForAll event raised by the WorkOrderNFT contract.
type WorkOrderNFTApprovalForAll struct {
	Owner    common.Address
	Operator common.Address
	Approved bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApprovalForAll is a free log retrieval operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed owner, address indexed operator, bool approved)
func (_WorkOrderNFT *WorkOrderNFTFilterer) FilterApprovalForAll(opts *bind.FilterOpts, owner []common.Address, operator []common.Address) (*WorkOrderNFTApprovalForAllIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.FilterLogs(opts, "ApprovalForAll", ownerRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTApprovalForAllIterator{contract: _WorkOrderNFT.contract, event: "ApprovalForAll", logs: logs, sub: sub}, nil
}

// WatchApprovalForAll is a free log subscription operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed owner, address indexed operator, bool approved)
func (_WorkOrderNFT *WorkOrderNFTFilterer) WatchApprovalForAll(opts *bind.WatchOpts, sink chan<- *WorkOrderNFTApprovalForAll, owner []common.Address, operator []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.WatchLogs(opts, "ApprovalForAll", ownerRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderNFTApprovalForAll)
				if err := _WorkOrderNFT.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApprovalForAll is a log parse operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed owner, address indexed operator, bool approved)
func (_WorkOrderNFT *WorkOrderNFTFilterer) ParseApprovalForAll(log types.Log) (*WorkOrderNFTApprovalForAll, error) {
	event := new(WorkOrderNFTApprovalForAll)
	if err := _WorkOrderNFT.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WorkOrderNFTBurnerAuthorizationUpdatedIterator is returned from FilterBurnerAuthorizationUpdated and is used to iterate over the raw logs and unpacked data for BurnerAuthorizationUpdated events raised by the WorkOrderNFT contract.
type WorkOrderNFTBurnerAuthorizationUpdatedIterator struct {
	Event *WorkOrderNFTBurnerAuthorizationUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WorkOrderNFTBurnerAuthorizationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderNFTBurnerAuthorizationUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WorkOrderNFTBurnerAuthorizationUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WorkOrderNFTBurnerAuthorizationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderNFTBurnerAuthorizationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderNFTBurnerAuthorizationUpdated represents a BurnerAuthorizationUpdated event raised by the WorkOrderNFT contract.
type WorkOrderNFTBurnerAuthorizationUpdated struct {
	Burner     common.Address
	Authorized bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterBurnerAuthorizationUpdated is a free log retrieval operation binding the contract event 0x79ddd8e03a8fdf7814e3568aba3d8e1a5508d58937d12dc82f72bdf33474a9d4.
//
// Solidity: event BurnerAuthorizationUpdated(address indexed burner, bool authorized)
func (_WorkOrderNFT *WorkOrderNFTFilterer) FilterBurnerAuthorizationUpdated(opts *bind.FilterOpts, burner []common.Address) (*WorkOrderNFTBurnerAuthorizationUpdatedIterator, error) {

	var burnerRule []interface{}
	for _, burnerItem := range burner {
		burnerRule = append(burnerRule, burnerItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.FilterLogs(opts, "BurnerAuthorizationUpdated", burnerRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTBurnerAuthorizationUpdatedIterator{contract: _WorkOrderNFT.contract, event: "BurnerAuthorizationUpdated", logs: logs, sub: sub}, nil
}

// WatchBurnerAuthorizationUpdated is a free log subscription operation binding the contract event 0x79ddd8e03a8fdf7814e3568aba3d8e1a5508d58937d12dc82f72bdf33474a9d4.
//
// Solidity: event BurnerAuthorizationUpdated(address indexed burner, bool authorized)
func (_WorkOrderNFT *WorkOrderNFTFilterer) WatchBurnerAuthorizationUpdated(opts *bind.WatchOpts, sink chan<- *WorkOrderNFTBurnerAuthorizationUpdated, burner []common.Address) (event.Subscription, error) {

	var burnerRule []interface{}
	for _, burnerItem := range burner {
		burnerRule = append(burnerRule, burnerItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.WatchLogs(opts, "BurnerAuthorizationUpdated", burnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderNFTBurnerAuthorizationUpdated)
				if err := _WorkOrderNFT.contract.UnpackLog(event, "BurnerAuthorizationUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBurnerAuthorizationUpdated is a log parse operation binding the contract event 0x79ddd8e03a8fdf7814e3568aba3d8e1a5508d58937d12dc82f72bdf33474a9d4.
//
// Solidity: event BurnerAuthorizationUpdated(address indexed burner, bool authorized)
func (_WorkOrderNFT *WorkOrderNFTFilterer) ParseBurnerAuthorizationUpdated(log types.Log) (*WorkOrderNFTBurnerAuthorizationUpdated, error) {
	event := new(WorkOrderNFTBurnerAuthorizationUpdated)
	if err := _WorkOrderNFT.contract.UnpackLog(event, "BurnerAuthorizationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WorkOrderNFTMinterAuthorizationUpdatedIterator is returned from FilterMinterAuthorizationUpdated and is used to iterate over the raw logs and unpacked data for MinterAuthorizationUpdated events raised by the WorkOrderNFT contract.
type WorkOrderNFTMinterAuthorizationUpdatedIterator struct {
	Event *WorkOrderNFTMinterAuthorizationUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WorkOrderNFTMinterAuthorizationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderNFTMinterAuthorizationUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WorkOrderNFTMinterAuthorizationUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WorkOrderNFTMinterAuthorizationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderNFTMinterAuthorizationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderNFTMinterAuthorizationUpdated represents a MinterAuthorizationUpdated event raised by the WorkOrderNFT contract.
type WorkOrderNFTMinterAuthorizationUpdated struct {
	Minter     common.Address
	Authorized bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterMinterAuthorizationUpdated is a free log retrieval operation binding the contract event 0x88c1c6714f705d1dc803916df67572ade5c57f4d8b466971fa7bcae160994f11.
//
// Solidity: event MinterAuthorizationUpdated(address indexed minter, bool authorized)
func (_WorkOrderNFT *WorkOrderNFTFilterer) FilterMinterAuthorizationUpdated(opts *bind.FilterOpts, minter []common.Address) (*WorkOrderNFTMinterAuthorizationUpdatedIterator, error) {

	var minterRule []interface{}
	for _, minterItem := range minter {
		minterRule = append(minterRule, minterItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.FilterLogs(opts, "MinterAuthorizationUpdated", minterRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTMinterAuthorizationUpdatedIterator{contract: _WorkOrderNFT.contract, event: "MinterAuthorizationUpdated", logs: logs, sub: sub}, nil
}

// WatchMinterAuthorizationUpdated is a free log subscription operation binding the contract event 0x88c1c6714f705d1dc803916df67572ade5c57f4d8b466971fa7bcae160994f11.
//
// Solidity: event MinterAuthorizationUpdated(address indexed minter, bool authorized)
func (_WorkOrderNFT *WorkOrderNFTFilterer) WatchMinterAuthorizationUpdated(opts *bind.WatchOpts, sink chan<- *WorkOrderNFTMinterAuthorizationUpdated, minter []common.Address) (event.Subscription, error) {

	var minterRule []interface{}
	for _, minterItem := range minter {
		minterRule = append(minterRule, minterItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.WatchLogs(opts, "MinterAuthorizationUpdated", minterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderNFTMinterAuthorizationUpdated)
				if err := _WorkOrderNFT.contract.UnpackLog(event, "MinterAuthorizationUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMinterAuthorizationUpdated is a log parse operation binding the contract event 0x88c1c6714f705d1dc803916df67572ade5c57f4d8b466971fa7bcae160994f11.
//
// Solidity: event MinterAuthorizationUpdated(address indexed minter, bool authorized)
func (_WorkOrderNFT *WorkOrderNFTFilterer) ParseMinterAuthorizationUpdated(log types.Log) (*WorkOrderNFTMinterAuthorizationUpdated, error) {
	event := new(WorkOrderNFTMinterAuthorizationUpdated)
	if err := _WorkOrderNFT.contract.UnpackLog(event, "MinterAuthorizationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WorkOrderNFTOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the WorkOrderNFT contract.
type WorkOrderNFTOwnershipTransferredIterator struct {
	Event *WorkOrderNFTOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WorkOrderNFTOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderNFTOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WorkOrderNFTOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WorkOrderNFTOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderNFTOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderNFTOwnershipTransferred represents a OwnershipTransferred event raised by the WorkOrderNFT contract.
type WorkOrderNFTOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WorkOrderNFT *WorkOrderNFTFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*WorkOrderNFTOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTOwnershipTransferredIterator{contract: _WorkOrderNFT.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WorkOrderNFT *WorkOrderNFTFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *WorkOrderNFTOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderNFTOwnershipTransferred)
				if err := _WorkOrderNFT.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WorkOrderNFT *WorkOrderNFTFilterer) ParseOwnershipTransferred(log types.Log) (*WorkOrderNFTOwnershipTransferred, error) {
	event := new(WorkOrderNFTOwnershipTransferred)
	if err := _WorkOrderNFT.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WorkOrderNFTTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the WorkOrderNFT contract.
type WorkOrderNFTTransferIterator struct {
	Event *WorkOrderNFTTransfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WorkOrderNFTTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderNFTTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WorkOrderNFTTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WorkOrderNFTTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderNFTTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderNFTTransfer represents a Transfer event raised by the WorkOrderNFT contract.
type WorkOrderNFTTransfer struct {
	From    common.Address
	To      common.Address
	TokenId *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (_WorkOrderNFT *WorkOrderNFTFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address, tokenId []*big.Int) (*WorkOrderNFTTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.FilterLogs(opts, "Transfer", fromRule, toRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTTransferIterator{contract: _WorkOrderNFT.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (_WorkOrderNFT *WorkOrderNFTFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *WorkOrderNFTTransfer, from []common.Address, to []common.Address, tokenId []*big.Int) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.WatchLogs(opts, "Transfer", fromRule, toRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderNFTTransfer)
				if err := _WorkOrderNFT.contract.UnpackLog(event, "Transfer", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (_WorkOrderNFT *WorkOrderNFTFilterer) ParseTransfer(log types.Log) (*WorkOrderNFTTransfer, error) {
	event := new(WorkOrderNFTTransfer)
	if err := _WorkOrderNFT.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WorkOrderNFTTransferOperatorAuthorizationUpdatedIterator is returned from FilterTransferOperatorAuthorizationUpdated and is used to iterate over the raw logs and unpacked data for TransferOperatorAuthorizationUpdated events raised by the WorkOrderNFT contract.
type WorkOrderNFTTransferOperatorAuthorizationUpdatedIterator struct {
	Event *WorkOrderNFTTransferOperatorAuthorizationUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WorkOrderNFTTransferOperatorAuthorizationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderNFTTransferOperatorAuthorizationUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WorkOrderNFTTransferOperatorAuthorizationUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WorkOrderNFTTransferOperatorAuthorizationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderNFTTransferOperatorAuthorizationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderNFTTransferOperatorAuthorizationUpdated represents a TransferOperatorAuthorizationUpdated event raised by the WorkOrderNFT contract.
type WorkOrderNFTTransferOperatorAuthorizationUpdated struct {
	Operator   common.Address
	Authorized bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterTransferOperatorAuthorizationUpdated is a free log retrieval operation binding the contract event 0x40344e04e9a6f63d918cf6d17676be7d591a1b18fc44bad8ef6b1eaa4991441e.
//
// Solidity: event TransferOperatorAuthorizationUpdated(address indexed operator, bool authorized)
func (_WorkOrderNFT *WorkOrderNFTFilterer) FilterTransferOperatorAuthorizationUpdated(opts *bind.FilterOpts, operator []common.Address) (*WorkOrderNFTTransferOperatorAuthorizationUpdatedIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.FilterLogs(opts, "TransferOperatorAuthorizationUpdated", operatorRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTTransferOperatorAuthorizationUpdatedIterator{contract: _WorkOrderNFT.contract, event: "TransferOperatorAuthorizationUpdated", logs: logs, sub: sub}, nil
}

// WatchTransferOperatorAuthorizationUpdated is a free log subscription operation binding the contract event 0x40344e04e9a6f63d918cf6d17676be7d591a1b18fc44bad8ef6b1eaa4991441e.
//
// Solidity: event TransferOperatorAuthorizationUpdated(address indexed operator, bool authorized)
func (_WorkOrderNFT *WorkOrderNFTFilterer) WatchTransferOperatorAuthorizationUpdated(opts *bind.WatchOpts, sink chan<- *WorkOrderNFTTransferOperatorAuthorizationUpdated, operator []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.WatchLogs(opts, "TransferOperatorAuthorizationUpdated", operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderNFTTransferOperatorAuthorizationUpdated)
				if err := _WorkOrderNFT.contract.UnpackLog(event, "TransferOperatorAuthorizationUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransferOperatorAuthorizationUpdated is a log parse operation binding the contract event 0x40344e04e9a6f63d918cf6d17676be7d591a1b18fc44bad8ef6b1eaa4991441e.
//
// Solidity: event TransferOperatorAuthorizationUpdated(address indexed operator, bool authorized)
func (_WorkOrderNFT *WorkOrderNFTFilterer) ParseTransferOperatorAuthorizationUpdated(log types.Log) (*WorkOrderNFTTransferOperatorAuthorizationUpdated, error) {
	event := new(WorkOrderNFTTransferOperatorAuthorizationUpdated)
	if err := _WorkOrderNFT.contract.UnpackLog(event, "TransferOperatorAuthorizationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WorkOrderNFTWorkOrderNFTMintedIterator is returned from FilterWorkOrderNFTMinted and is used to iterate over the raw logs and unpacked data for WorkOrderNFTMinted events raised by the WorkOrderNFT contract.
type WorkOrderNFTWorkOrderNFTMintedIterator struct {
	Event *WorkOrderNFTWorkOrderNFTMinted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WorkOrderNFTWorkOrderNFTMintedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderNFTWorkOrderNFTMinted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WorkOrderNFTWorkOrderNFTMinted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WorkOrderNFTWorkOrderNFTMintedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderNFTWorkOrderNFTMintedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderNFTWorkOrderNFTMinted represents a WorkOrderNFTMinted event raised by the WorkOrderNFT contract.
type WorkOrderNFTWorkOrderNFTMinted struct {
	WorkOrderId [32]byte
	TokenId     *big.Int
	Recipient   common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterWorkOrderNFTMinted is a free log retrieval operation binding the contract event 0x466cacb4855b0dd543d7f6d82b46dbd664edfb75df1c8b6c968e022da92ee412.
//
// Solidity: event WorkOrderNFTMinted(bytes32 indexed workOrderId, uint256 indexed tokenId, address indexed recipient)
func (_WorkOrderNFT *WorkOrderNFTFilterer) FilterWorkOrderNFTMinted(opts *bind.FilterOpts, workOrderId [][32]byte, tokenId []*big.Int, recipient []common.Address) (*WorkOrderNFTWorkOrderNFTMintedIterator, error) {

	var workOrderIdRule []interface{}
	for _, workOrderIdItem := range workOrderId {
		workOrderIdRule = append(workOrderIdRule, workOrderIdItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.FilterLogs(opts, "WorkOrderNFTMinted", workOrderIdRule, tokenIdRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderNFTWorkOrderNFTMintedIterator{contract: _WorkOrderNFT.contract, event: "WorkOrderNFTMinted", logs: logs, sub: sub}, nil
}

// WatchWorkOrderNFTMinted is a free log subscription operation binding the contract event 0x466cacb4855b0dd543d7f6d82b46dbd664edfb75df1c8b6c968e022da92ee412.
//
// Solidity: event WorkOrderNFTMinted(bytes32 indexed workOrderId, uint256 indexed tokenId, address indexed recipient)
func (_WorkOrderNFT *WorkOrderNFTFilterer) WatchWorkOrderNFTMinted(opts *bind.WatchOpts, sink chan<- *WorkOrderNFTWorkOrderNFTMinted, workOrderId [][32]byte, tokenId []*big.Int, recipient []common.Address) (event.Subscription, error) {

	var workOrderIdRule []interface{}
	for _, workOrderIdItem := range workOrderId {
		workOrderIdRule = append(workOrderIdRule, workOrderIdItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _WorkOrderNFT.contract.WatchLogs(opts, "WorkOrderNFTMinted", workOrderIdRule, tokenIdRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderNFTWorkOrderNFTMinted)
				if err := _WorkOrderNFT.contract.UnpackLog(event, "WorkOrderNFTMinted", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWorkOrderNFTMinted is a log parse operation binding the contract event 0x466cacb4855b0dd543d7f6d82b46dbd664edfb75df1c8b6c968e022da92ee412.
//
// Solidity: event WorkOrderNFTMinted(bytes32 indexed workOrderId, uint256 indexed tokenId, address indexed recipient)
func (_WorkOrderNFT *WorkOrderNFTFilterer) ParseWorkOrderNFTMinted(log types.Log) (*WorkOrderNFTWorkOrderNFTMinted, error) {
	event := new(WorkOrderNFTWorkOrderNFTMinted)
	if err := _WorkOrderNFT.contract.UnpackLog(event, "WorkOrderNFTMinted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
