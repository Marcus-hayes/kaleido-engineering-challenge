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

// WorkOrderAuditMetaData contains all meta data concerning the WorkOrderAudit contract.
var WorkOrderAuditMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"initialOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"authorizedWriters\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"recordWorkOrderEvent\",\"inputs\":[{\"name\":\"eventId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"workOrderId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"eventType\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"payloadHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"recordedEventIds\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setWriterAuthorization\",\"inputs\":[{\"name\":\"writer\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"authorized\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"WorkOrderEventRecorded\",\"inputs\":[{\"name\":\"eventId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"workOrderId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"eventType\",\"type\":\"uint8\",\"indexed\":true,\"internalType\":\"uint8\"},{\"name\":\"actor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"payloadHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"WriterAuthorizationUpdated\",\"inputs\":[{\"name\":\"writer\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"authorized\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"DuplicateEvent\",\"inputs\":[{\"name\":\"eventId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"InvalidEventId\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidEventType\",\"inputs\":[{\"name\":\"eventType\",\"type\":\"uint8\",\"internalType\":\"uint8\"}]},{\"type\":\"error\",\"name\":\"InvalidWorkOrderId\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"UnauthorizedWriter\",\"inputs\":[{\"name\":\"writer\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
}

// WorkOrderAuditABI is the input ABI used to generate the binding from.
// Deprecated: Use WorkOrderAuditMetaData.ABI instead.
var WorkOrderAuditABI = WorkOrderAuditMetaData.ABI

// WorkOrderAudit is an auto generated Go binding around an Ethereum contract.
type WorkOrderAudit struct {
	WorkOrderAuditCaller     // Read-only binding to the contract
	WorkOrderAuditTransactor // Write-only binding to the contract
	WorkOrderAuditFilterer   // Log filterer for contract events
}

// WorkOrderAuditCaller is an auto generated read-only Go binding around an Ethereum contract.
type WorkOrderAuditCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WorkOrderAuditTransactor is an auto generated write-only Go binding around an Ethereum contract.
type WorkOrderAuditTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WorkOrderAuditFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type WorkOrderAuditFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WorkOrderAuditSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type WorkOrderAuditSession struct {
	Contract     *WorkOrderAudit   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// WorkOrderAuditCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type WorkOrderAuditCallerSession struct {
	Contract *WorkOrderAuditCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// WorkOrderAuditTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type WorkOrderAuditTransactorSession struct {
	Contract     *WorkOrderAuditTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// WorkOrderAuditRaw is an auto generated low-level Go binding around an Ethereum contract.
type WorkOrderAuditRaw struct {
	Contract *WorkOrderAudit // Generic contract binding to access the raw methods on
}

// WorkOrderAuditCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type WorkOrderAuditCallerRaw struct {
	Contract *WorkOrderAuditCaller // Generic read-only contract binding to access the raw methods on
}

// WorkOrderAuditTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type WorkOrderAuditTransactorRaw struct {
	Contract *WorkOrderAuditTransactor // Generic write-only contract binding to access the raw methods on
}

// NewWorkOrderAudit creates a new instance of WorkOrderAudit, bound to a specific deployed contract.
func NewWorkOrderAudit(address common.Address, backend bind.ContractBackend) (*WorkOrderAudit, error) {
	contract, err := bindWorkOrderAudit(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &WorkOrderAudit{WorkOrderAuditCaller: WorkOrderAuditCaller{contract: contract}, WorkOrderAuditTransactor: WorkOrderAuditTransactor{contract: contract}, WorkOrderAuditFilterer: WorkOrderAuditFilterer{contract: contract}}, nil
}

// NewWorkOrderAuditCaller creates a new read-only instance of WorkOrderAudit, bound to a specific deployed contract.
func NewWorkOrderAuditCaller(address common.Address, caller bind.ContractCaller) (*WorkOrderAuditCaller, error) {
	contract, err := bindWorkOrderAudit(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &WorkOrderAuditCaller{contract: contract}, nil
}

// NewWorkOrderAuditTransactor creates a new write-only instance of WorkOrderAudit, bound to a specific deployed contract.
func NewWorkOrderAuditTransactor(address common.Address, transactor bind.ContractTransactor) (*WorkOrderAuditTransactor, error) {
	contract, err := bindWorkOrderAudit(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &WorkOrderAuditTransactor{contract: contract}, nil
}

// NewWorkOrderAuditFilterer creates a new log filterer instance of WorkOrderAudit, bound to a specific deployed contract.
func NewWorkOrderAuditFilterer(address common.Address, filterer bind.ContractFilterer) (*WorkOrderAuditFilterer, error) {
	contract, err := bindWorkOrderAudit(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &WorkOrderAuditFilterer{contract: contract}, nil
}

// bindWorkOrderAudit binds a generic wrapper to an already deployed contract.
func bindWorkOrderAudit(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := WorkOrderAuditMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WorkOrderAudit *WorkOrderAuditRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WorkOrderAudit.Contract.WorkOrderAuditCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WorkOrderAudit *WorkOrderAuditRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.WorkOrderAuditTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WorkOrderAudit *WorkOrderAuditRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.WorkOrderAuditTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WorkOrderAudit *WorkOrderAuditCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WorkOrderAudit.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WorkOrderAudit *WorkOrderAuditTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WorkOrderAudit *WorkOrderAuditTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.contract.Transact(opts, method, params...)
}

// AuthorizedWriters is a free data retrieval call binding the contract method 0x526241a8.
//
// Solidity: function authorizedWriters(address ) view returns(bool)
func (_WorkOrderAudit *WorkOrderAuditCaller) AuthorizedWriters(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _WorkOrderAudit.contract.Call(opts, &out, "authorizedWriters", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// AuthorizedWriters is a free data retrieval call binding the contract method 0x526241a8.
//
// Solidity: function authorizedWriters(address ) view returns(bool)
func (_WorkOrderAudit *WorkOrderAuditSession) AuthorizedWriters(arg0 common.Address) (bool, error) {
	return _WorkOrderAudit.Contract.AuthorizedWriters(&_WorkOrderAudit.CallOpts, arg0)
}

// AuthorizedWriters is a free data retrieval call binding the contract method 0x526241a8.
//
// Solidity: function authorizedWriters(address ) view returns(bool)
func (_WorkOrderAudit *WorkOrderAuditCallerSession) AuthorizedWriters(arg0 common.Address) (bool, error) {
	return _WorkOrderAudit.Contract.AuthorizedWriters(&_WorkOrderAudit.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WorkOrderAudit *WorkOrderAuditCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WorkOrderAudit.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WorkOrderAudit *WorkOrderAuditSession) Owner() (common.Address, error) {
	return _WorkOrderAudit.Contract.Owner(&_WorkOrderAudit.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WorkOrderAudit *WorkOrderAuditCallerSession) Owner() (common.Address, error) {
	return _WorkOrderAudit.Contract.Owner(&_WorkOrderAudit.CallOpts)
}

// RecordedEventIds is a free data retrieval call binding the contract method 0xd7ea6edb.
//
// Solidity: function recordedEventIds(bytes32 ) view returns(bool)
func (_WorkOrderAudit *WorkOrderAuditCaller) RecordedEventIds(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _WorkOrderAudit.contract.Call(opts, &out, "recordedEventIds", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// RecordedEventIds is a free data retrieval call binding the contract method 0xd7ea6edb.
//
// Solidity: function recordedEventIds(bytes32 ) view returns(bool)
func (_WorkOrderAudit *WorkOrderAuditSession) RecordedEventIds(arg0 [32]byte) (bool, error) {
	return _WorkOrderAudit.Contract.RecordedEventIds(&_WorkOrderAudit.CallOpts, arg0)
}

// RecordedEventIds is a free data retrieval call binding the contract method 0xd7ea6edb.
//
// Solidity: function recordedEventIds(bytes32 ) view returns(bool)
func (_WorkOrderAudit *WorkOrderAuditCallerSession) RecordedEventIds(arg0 [32]byte) (bool, error) {
	return _WorkOrderAudit.Contract.RecordedEventIds(&_WorkOrderAudit.CallOpts, arg0)
}

// RecordWorkOrderEvent is a paid mutator transaction binding the contract method 0x81cfe80e.
//
// Solidity: function recordWorkOrderEvent(bytes32 eventId, bytes32 workOrderId, uint8 eventType, bytes32 payloadHash) returns()
func (_WorkOrderAudit *WorkOrderAuditTransactor) RecordWorkOrderEvent(opts *bind.TransactOpts, eventId [32]byte, workOrderId [32]byte, eventType uint8, payloadHash [32]byte) (*types.Transaction, error) {
	return _WorkOrderAudit.contract.Transact(opts, "recordWorkOrderEvent", eventId, workOrderId, eventType, payloadHash)
}

// RecordWorkOrderEvent is a paid mutator transaction binding the contract method 0x81cfe80e.
//
// Solidity: function recordWorkOrderEvent(bytes32 eventId, bytes32 workOrderId, uint8 eventType, bytes32 payloadHash) returns()
func (_WorkOrderAudit *WorkOrderAuditSession) RecordWorkOrderEvent(eventId [32]byte, workOrderId [32]byte, eventType uint8, payloadHash [32]byte) (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.RecordWorkOrderEvent(&_WorkOrderAudit.TransactOpts, eventId, workOrderId, eventType, payloadHash)
}

// RecordWorkOrderEvent is a paid mutator transaction binding the contract method 0x81cfe80e.
//
// Solidity: function recordWorkOrderEvent(bytes32 eventId, bytes32 workOrderId, uint8 eventType, bytes32 payloadHash) returns()
func (_WorkOrderAudit *WorkOrderAuditTransactorSession) RecordWorkOrderEvent(eventId [32]byte, workOrderId [32]byte, eventType uint8, payloadHash [32]byte) (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.RecordWorkOrderEvent(&_WorkOrderAudit.TransactOpts, eventId, workOrderId, eventType, payloadHash)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WorkOrderAudit *WorkOrderAuditTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WorkOrderAudit.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WorkOrderAudit *WorkOrderAuditSession) RenounceOwnership() (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.RenounceOwnership(&_WorkOrderAudit.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WorkOrderAudit *WorkOrderAuditTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.RenounceOwnership(&_WorkOrderAudit.TransactOpts)
}

// SetWriterAuthorization is a paid mutator transaction binding the contract method 0xfe023b5f.
//
// Solidity: function setWriterAuthorization(address writer, bool authorized) returns()
func (_WorkOrderAudit *WorkOrderAuditTransactor) SetWriterAuthorization(opts *bind.TransactOpts, writer common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderAudit.contract.Transact(opts, "setWriterAuthorization", writer, authorized)
}

// SetWriterAuthorization is a paid mutator transaction binding the contract method 0xfe023b5f.
//
// Solidity: function setWriterAuthorization(address writer, bool authorized) returns()
func (_WorkOrderAudit *WorkOrderAuditSession) SetWriterAuthorization(writer common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.SetWriterAuthorization(&_WorkOrderAudit.TransactOpts, writer, authorized)
}

// SetWriterAuthorization is a paid mutator transaction binding the contract method 0xfe023b5f.
//
// Solidity: function setWriterAuthorization(address writer, bool authorized) returns()
func (_WorkOrderAudit *WorkOrderAuditTransactorSession) SetWriterAuthorization(writer common.Address, authorized bool) (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.SetWriterAuthorization(&_WorkOrderAudit.TransactOpts, writer, authorized)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WorkOrderAudit *WorkOrderAuditTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _WorkOrderAudit.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WorkOrderAudit *WorkOrderAuditSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.TransferOwnership(&_WorkOrderAudit.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WorkOrderAudit *WorkOrderAuditTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _WorkOrderAudit.Contract.TransferOwnership(&_WorkOrderAudit.TransactOpts, newOwner)
}

// WorkOrderAuditOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the WorkOrderAudit contract.
type WorkOrderAuditOwnershipTransferredIterator struct {
	Event *WorkOrderAuditOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *WorkOrderAuditOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderAuditOwnershipTransferred)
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
		it.Event = new(WorkOrderAuditOwnershipTransferred)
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
func (it *WorkOrderAuditOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderAuditOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderAuditOwnershipTransferred represents a OwnershipTransferred event raised by the WorkOrderAudit contract.
type WorkOrderAuditOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WorkOrderAudit *WorkOrderAuditFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*WorkOrderAuditOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _WorkOrderAudit.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderAuditOwnershipTransferredIterator{contract: _WorkOrderAudit.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WorkOrderAudit *WorkOrderAuditFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *WorkOrderAuditOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _WorkOrderAudit.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderAuditOwnershipTransferred)
				if err := _WorkOrderAudit.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_WorkOrderAudit *WorkOrderAuditFilterer) ParseOwnershipTransferred(log types.Log) (*WorkOrderAuditOwnershipTransferred, error) {
	event := new(WorkOrderAuditOwnershipTransferred)
	if err := _WorkOrderAudit.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WorkOrderAuditWorkOrderEventRecordedIterator is returned from FilterWorkOrderEventRecorded and is used to iterate over the raw logs and unpacked data for WorkOrderEventRecorded events raised by the WorkOrderAudit contract.
type WorkOrderAuditWorkOrderEventRecordedIterator struct {
	Event *WorkOrderAuditWorkOrderEventRecorded // Event containing the contract specifics and raw log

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
func (it *WorkOrderAuditWorkOrderEventRecordedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderAuditWorkOrderEventRecorded)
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
		it.Event = new(WorkOrderAuditWorkOrderEventRecorded)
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
func (it *WorkOrderAuditWorkOrderEventRecordedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderAuditWorkOrderEventRecordedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderAuditWorkOrderEventRecorded represents a WorkOrderEventRecorded event raised by the WorkOrderAudit contract.
type WorkOrderAuditWorkOrderEventRecorded struct {
	EventId     [32]byte
	WorkOrderId [32]byte
	EventType   uint8
	Actor       common.Address
	PayloadHash [32]byte
	Timestamp   *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterWorkOrderEventRecorded is a free log retrieval operation binding the contract event 0x431ce5170a7ae770f93231f8d4cbdc7b31bee91a727764d07b9fb965a01049bb.
//
// Solidity: event WorkOrderEventRecorded(bytes32 indexed eventId, bytes32 indexed workOrderId, uint8 indexed eventType, address actor, bytes32 payloadHash, uint256 timestamp)
func (_WorkOrderAudit *WorkOrderAuditFilterer) FilterWorkOrderEventRecorded(opts *bind.FilterOpts, eventId [][32]byte, workOrderId [][32]byte, eventType []uint8) (*WorkOrderAuditWorkOrderEventRecordedIterator, error) {

	var eventIdRule []interface{}
	for _, eventIdItem := range eventId {
		eventIdRule = append(eventIdRule, eventIdItem)
	}
	var workOrderIdRule []interface{}
	for _, workOrderIdItem := range workOrderId {
		workOrderIdRule = append(workOrderIdRule, workOrderIdItem)
	}
	var eventTypeRule []interface{}
	for _, eventTypeItem := range eventType {
		eventTypeRule = append(eventTypeRule, eventTypeItem)
	}

	logs, sub, err := _WorkOrderAudit.contract.FilterLogs(opts, "WorkOrderEventRecorded", eventIdRule, workOrderIdRule, eventTypeRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderAuditWorkOrderEventRecordedIterator{contract: _WorkOrderAudit.contract, event: "WorkOrderEventRecorded", logs: logs, sub: sub}, nil
}

// WatchWorkOrderEventRecorded is a free log subscription operation binding the contract event 0x431ce5170a7ae770f93231f8d4cbdc7b31bee91a727764d07b9fb965a01049bb.
//
// Solidity: event WorkOrderEventRecorded(bytes32 indexed eventId, bytes32 indexed workOrderId, uint8 indexed eventType, address actor, bytes32 payloadHash, uint256 timestamp)
func (_WorkOrderAudit *WorkOrderAuditFilterer) WatchWorkOrderEventRecorded(opts *bind.WatchOpts, sink chan<- *WorkOrderAuditWorkOrderEventRecorded, eventId [][32]byte, workOrderId [][32]byte, eventType []uint8) (event.Subscription, error) {

	var eventIdRule []interface{}
	for _, eventIdItem := range eventId {
		eventIdRule = append(eventIdRule, eventIdItem)
	}
	var workOrderIdRule []interface{}
	for _, workOrderIdItem := range workOrderId {
		workOrderIdRule = append(workOrderIdRule, workOrderIdItem)
	}
	var eventTypeRule []interface{}
	for _, eventTypeItem := range eventType {
		eventTypeRule = append(eventTypeRule, eventTypeItem)
	}

	logs, sub, err := _WorkOrderAudit.contract.WatchLogs(opts, "WorkOrderEventRecorded", eventIdRule, workOrderIdRule, eventTypeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderAuditWorkOrderEventRecorded)
				if err := _WorkOrderAudit.contract.UnpackLog(event, "WorkOrderEventRecorded", log); err != nil {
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

// ParseWorkOrderEventRecorded is a log parse operation binding the contract event 0x431ce5170a7ae770f93231f8d4cbdc7b31bee91a727764d07b9fb965a01049bb.
//
// Solidity: event WorkOrderEventRecorded(bytes32 indexed eventId, bytes32 indexed workOrderId, uint8 indexed eventType, address actor, bytes32 payloadHash, uint256 timestamp)
func (_WorkOrderAudit *WorkOrderAuditFilterer) ParseWorkOrderEventRecorded(log types.Log) (*WorkOrderAuditWorkOrderEventRecorded, error) {
	event := new(WorkOrderAuditWorkOrderEventRecorded)
	if err := _WorkOrderAudit.contract.UnpackLog(event, "WorkOrderEventRecorded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WorkOrderAuditWriterAuthorizationUpdatedIterator is returned from FilterWriterAuthorizationUpdated and is used to iterate over the raw logs and unpacked data for WriterAuthorizationUpdated events raised by the WorkOrderAudit contract.
type WorkOrderAuditWriterAuthorizationUpdatedIterator struct {
	Event *WorkOrderAuditWriterAuthorizationUpdated // Event containing the contract specifics and raw log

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
func (it *WorkOrderAuditWriterAuthorizationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WorkOrderAuditWriterAuthorizationUpdated)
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
		it.Event = new(WorkOrderAuditWriterAuthorizationUpdated)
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
func (it *WorkOrderAuditWriterAuthorizationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WorkOrderAuditWriterAuthorizationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WorkOrderAuditWriterAuthorizationUpdated represents a WriterAuthorizationUpdated event raised by the WorkOrderAudit contract.
type WorkOrderAuditWriterAuthorizationUpdated struct {
	Writer     common.Address
	Authorized bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterWriterAuthorizationUpdated is a free log retrieval operation binding the contract event 0xa356cd9fa06f93ff3064cd1edfea27d8e05c272871977892da10bbcedf2dde2e.
//
// Solidity: event WriterAuthorizationUpdated(address indexed writer, bool authorized)
func (_WorkOrderAudit *WorkOrderAuditFilterer) FilterWriterAuthorizationUpdated(opts *bind.FilterOpts, writer []common.Address) (*WorkOrderAuditWriterAuthorizationUpdatedIterator, error) {

	var writerRule []interface{}
	for _, writerItem := range writer {
		writerRule = append(writerRule, writerItem)
	}

	logs, sub, err := _WorkOrderAudit.contract.FilterLogs(opts, "WriterAuthorizationUpdated", writerRule)
	if err != nil {
		return nil, err
	}
	return &WorkOrderAuditWriterAuthorizationUpdatedIterator{contract: _WorkOrderAudit.contract, event: "WriterAuthorizationUpdated", logs: logs, sub: sub}, nil
}

// WatchWriterAuthorizationUpdated is a free log subscription operation binding the contract event 0xa356cd9fa06f93ff3064cd1edfea27d8e05c272871977892da10bbcedf2dde2e.
//
// Solidity: event WriterAuthorizationUpdated(address indexed writer, bool authorized)
func (_WorkOrderAudit *WorkOrderAuditFilterer) WatchWriterAuthorizationUpdated(opts *bind.WatchOpts, sink chan<- *WorkOrderAuditWriterAuthorizationUpdated, writer []common.Address) (event.Subscription, error) {

	var writerRule []interface{}
	for _, writerItem := range writer {
		writerRule = append(writerRule, writerItem)
	}

	logs, sub, err := _WorkOrderAudit.contract.WatchLogs(opts, "WriterAuthorizationUpdated", writerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WorkOrderAuditWriterAuthorizationUpdated)
				if err := _WorkOrderAudit.contract.UnpackLog(event, "WriterAuthorizationUpdated", log); err != nil {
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

// ParseWriterAuthorizationUpdated is a log parse operation binding the contract event 0xa356cd9fa06f93ff3064cd1edfea27d8e05c272871977892da10bbcedf2dde2e.
//
// Solidity: event WriterAuthorizationUpdated(address indexed writer, bool authorized)
func (_WorkOrderAudit *WorkOrderAuditFilterer) ParseWriterAuthorizationUpdated(log types.Log) (*WorkOrderAuditWriterAuthorizationUpdated, error) {
	event := new(WorkOrderAuditWriterAuthorizationUpdated)
	if err := _WorkOrderAudit.contract.UnpackLog(event, "WriterAuthorizationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
