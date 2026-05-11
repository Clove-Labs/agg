// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package abigen

import (
	"errors"
	"math/big"
	"strings"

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
)

// RfqSettlementQuoteSlice is an auto generated low-level Go binding around an user-defined struct.
type RfqSettlementQuoteSlice struct {
	ReservationId    [32]byte
	OrderId          [32]byte
	Maker            common.Address
	ProceedsReceiver common.Address
	InputAmount      *big.Int
	OutputAmount     *big.Int
}

// RfqSettlementRfqQuote is an auto generated low-level Go binding around an user-defined struct.
type RfqSettlementRfqQuote struct {
	QuoteId    [32]byte
	Taker      common.Address
	Recipient  common.Address
	SellToken  common.Address
	BuyToken   common.Address
	SellAmount *big.Int
	BuyAmount  *big.Int
	FeeAmount  *big.Int
	Expiry     uint64
}

// RfqSettlementMetaData contains all meta data concerning the RfqSettlement contract.
var RfqSettlementMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"admin\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"initialAccountLedger\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"initialVault\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"initialFeeCollector\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DOMAIN_SEPARATOR\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"OPERATOR_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"PAUSER_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"QUOTE_SLICE_TYPEHASH\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RFQ_QUOTE_TYPEHASH\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accountLedger\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"computeQuoteStructHash\",\"inputs\":[{\"name\":\"quote\",\"type\":\"tuple\",\"internalType\":\"structRfqSettlement.RfqQuote\",\"components\":[{\"name\":\"quoteId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"taker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"sellToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"buyToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"sellAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"buyAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"expiry\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]},{\"name\":\"slices\",\"type\":\"tuple[]\",\"internalType\":\"structRfqSettlement.QuoteSlice[]\",\"components\":[{\"name\":\"reservationId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"orderId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"maker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"proceedsReceiver\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"inputAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"outputAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"pure\"},{\"type\":\"function\",\"name\":\"computeSliceHash\",\"inputs\":[{\"name\":\"slice\",\"type\":\"tuple\",\"internalType\":\"structRfqSettlement.QuoteSlice\",\"components\":[{\"name\":\"reservationId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"orderId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"maker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"proceedsReceiver\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"inputAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"outputAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"pure\"},{\"type\":\"function\",\"name\":\"eip712Domain\",\"inputs\":[],\"outputs\":[{\"name\":\"fields\",\"type\":\"bytes1\",\"internalType\":\"bytes1\"},{\"name\":\"name\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"version\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"chainId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"verifyingContract\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"salt\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"extensions\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"feeCollector\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"paused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"quoteConsumed\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"callerConfirmation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setFeeCollector\",\"inputs\":[{\"name\":\"newFeeCollector\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"settleRfqQuote\",\"inputs\":[{\"name\":\"quote\",\"type\":\"tuple\",\"internalType\":\"structRfqSettlement.RfqQuote\",\"components\":[{\"name\":\"quoteId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"taker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"sellToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"buyToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"sellAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"buyAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"expiry\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]},{\"name\":\"slices\",\"type\":\"tuple[]\",\"internalType\":\"structRfqSettlement.QuoteSlice[]\",\"components\":[{\"name\":\"reservationId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"orderId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"maker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"proceedsReceiver\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"inputAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"outputAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"operatorSig\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"unpause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"vault\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"verifyQuote\",\"inputs\":[{\"name\":\"quote\",\"type\":\"tuple\",\"internalType\":\"structRfqSettlement.RfqQuote\",\"components\":[{\"name\":\"quoteId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"taker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"sellToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"buyToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"sellAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"buyAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"expiry\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]},{\"name\":\"slices\",\"type\":\"tuple[]\",\"internalType\":\"structRfqSettlement.QuoteSlice[]\",\"components\":[{\"name\":\"reservationId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"orderId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"maker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"proceedsReceiver\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"inputAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"outputAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"operatorSig\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"EIP712DomainChanged\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FeeCollectorSet\",\"inputs\":[{\"name\":\"previousFeeCollector\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newFeeCollector\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Paused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RfqFilled\",\"inputs\":[{\"name\":\"quoteId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"taker\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sellToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"buyToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"sellAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"buyAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"sliceCount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RfqSliceSettled\",\"inputs\":[{\"name\":\"quoteId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"reservationId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"orderId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"maker\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"sellToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"buyToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"inputAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"outputAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unpaused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AccessControlBadConfirmation\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AccessControlUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"neededRole\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"EnforcedPause\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ExpectedPause\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidOperatorSignature\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRecipient\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidShortString\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidSliceTotals\",\"inputs\":[{\"name\":\"expectedInput\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"actualInput\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"expectedOutput\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"actualOutput\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"QuoteAlreadyConsumed\",\"inputs\":[{\"name\":\"quoteId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"QuoteExpired\",\"inputs\":[{\"name\":\"expiry\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"currentTimestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ReentrancyGuardReentrantCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SafeERC20FailedOperation\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"StringTooLong\",\"inputs\":[{\"name\":\"str\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"UnauthorizedTaker\",\"inputs\":[{\"name\":\"caller\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"expected\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ZeroAddress\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ZeroAmount\",\"inputs\":[]}]",
}

// RfqSettlementABI is the input ABI used to generate the binding from.
// Deprecated: Use RfqSettlementMetaData.ABI instead.
var RfqSettlementABI = RfqSettlementMetaData.ABI

// RfqSettlement is an auto generated Go binding around an Ethereum contract.
type RfqSettlement struct {
	RfqSettlementCaller     // Read-only binding to the contract
	RfqSettlementTransactor // Write-only binding to the contract
	RfqSettlementFilterer   // Log filterer for contract events
}

// RfqSettlementCaller is an auto generated read-only Go binding around an Ethereum contract.
type RfqSettlementCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RfqSettlementTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RfqSettlementTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RfqSettlementFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RfqSettlementFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RfqSettlementSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RfqSettlementSession struct {
	Contract     *RfqSettlement    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RfqSettlementCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RfqSettlementCallerSession struct {
	Contract *RfqSettlementCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// RfqSettlementTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RfqSettlementTransactorSession struct {
	Contract     *RfqSettlementTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// RfqSettlementRaw is an auto generated low-level Go binding around an Ethereum contract.
type RfqSettlementRaw struct {
	Contract *RfqSettlement // Generic contract binding to access the raw methods on
}

// RfqSettlementCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RfqSettlementCallerRaw struct {
	Contract *RfqSettlementCaller // Generic read-only contract binding to access the raw methods on
}

// RfqSettlementTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RfqSettlementTransactorRaw struct {
	Contract *RfqSettlementTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRfqSettlement creates a new instance of RfqSettlement, bound to a specific deployed contract.
func NewRfqSettlement(address common.Address, backend bind.ContractBackend) (*RfqSettlement, error) {
	contract, err := bindRfqSettlement(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RfqSettlement{RfqSettlementCaller: RfqSettlementCaller{contract: contract}, RfqSettlementTransactor: RfqSettlementTransactor{contract: contract}, RfqSettlementFilterer: RfqSettlementFilterer{contract: contract}}, nil
}

// NewRfqSettlementCaller creates a new read-only instance of RfqSettlement, bound to a specific deployed contract.
func NewRfqSettlementCaller(address common.Address, caller bind.ContractCaller) (*RfqSettlementCaller, error) {
	contract, err := bindRfqSettlement(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RfqSettlementCaller{contract: contract}, nil
}

// NewRfqSettlementTransactor creates a new write-only instance of RfqSettlement, bound to a specific deployed contract.
func NewRfqSettlementTransactor(address common.Address, transactor bind.ContractTransactor) (*RfqSettlementTransactor, error) {
	contract, err := bindRfqSettlement(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RfqSettlementTransactor{contract: contract}, nil
}

// NewRfqSettlementFilterer creates a new log filterer instance of RfqSettlement, bound to a specific deployed contract.
func NewRfqSettlementFilterer(address common.Address, filterer bind.ContractFilterer) (*RfqSettlementFilterer, error) {
	contract, err := bindRfqSettlement(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RfqSettlementFilterer{contract: contract}, nil
}

// bindRfqSettlement binds a generic wrapper to an already deployed contract.
func bindRfqSettlement(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RfqSettlementMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RfqSettlement *RfqSettlementRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RfqSettlement.Contract.RfqSettlementCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RfqSettlement *RfqSettlementRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RfqSettlement.Contract.RfqSettlementTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RfqSettlement *RfqSettlementRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RfqSettlement.Contract.RfqSettlementTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RfqSettlement *RfqSettlementCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RfqSettlement.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RfqSettlement *RfqSettlementTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RfqSettlement.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RfqSettlement *RfqSettlementTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RfqSettlement.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_RfqSettlement *RfqSettlementSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _RfqSettlement.Contract.DEFAULTADMINROLE(&_RfqSettlement.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _RfqSettlement.Contract.DEFAULTADMINROLE(&_RfqSettlement.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_RfqSettlement *RfqSettlementSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _RfqSettlement.Contract.DOMAINSEPARATOR(&_RfqSettlement.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _RfqSettlement.Contract.DOMAINSEPARATOR(&_RfqSettlement.CallOpts)
}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCaller) OPERATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "OPERATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_RfqSettlement *RfqSettlementSession) OPERATORROLE() ([32]byte, error) {
	return _RfqSettlement.Contract.OPERATORROLE(&_RfqSettlement.CallOpts)
}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCallerSession) OPERATORROLE() ([32]byte, error) {
	return _RfqSettlement.Contract.OPERATORROLE(&_RfqSettlement.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCaller) PAUSERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "PAUSER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_RfqSettlement *RfqSettlementSession) PAUSERROLE() ([32]byte, error) {
	return _RfqSettlement.Contract.PAUSERROLE(&_RfqSettlement.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCallerSession) PAUSERROLE() ([32]byte, error) {
	return _RfqSettlement.Contract.PAUSERROLE(&_RfqSettlement.CallOpts)
}

// QUOTESLICETYPEHASH is a free data retrieval call binding the contract method 0x6a12998b.
//
// Solidity: function QUOTE_SLICE_TYPEHASH() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCaller) QUOTESLICETYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "QUOTE_SLICE_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// QUOTESLICETYPEHASH is a free data retrieval call binding the contract method 0x6a12998b.
//
// Solidity: function QUOTE_SLICE_TYPEHASH() view returns(bytes32)
func (_RfqSettlement *RfqSettlementSession) QUOTESLICETYPEHASH() ([32]byte, error) {
	return _RfqSettlement.Contract.QUOTESLICETYPEHASH(&_RfqSettlement.CallOpts)
}

// QUOTESLICETYPEHASH is a free data retrieval call binding the contract method 0x6a12998b.
//
// Solidity: function QUOTE_SLICE_TYPEHASH() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCallerSession) QUOTESLICETYPEHASH() ([32]byte, error) {
	return _RfqSettlement.Contract.QUOTESLICETYPEHASH(&_RfqSettlement.CallOpts)
}

// RFQQUOTETYPEHASH is a free data retrieval call binding the contract method 0x70bdc1ff.
//
// Solidity: function RFQ_QUOTE_TYPEHASH() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCaller) RFQQUOTETYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "RFQ_QUOTE_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RFQQUOTETYPEHASH is a free data retrieval call binding the contract method 0x70bdc1ff.
//
// Solidity: function RFQ_QUOTE_TYPEHASH() view returns(bytes32)
func (_RfqSettlement *RfqSettlementSession) RFQQUOTETYPEHASH() ([32]byte, error) {
	return _RfqSettlement.Contract.RFQQUOTETYPEHASH(&_RfqSettlement.CallOpts)
}

// RFQQUOTETYPEHASH is a free data retrieval call binding the contract method 0x70bdc1ff.
//
// Solidity: function RFQ_QUOTE_TYPEHASH() view returns(bytes32)
func (_RfqSettlement *RfqSettlementCallerSession) RFQQUOTETYPEHASH() ([32]byte, error) {
	return _RfqSettlement.Contract.RFQQUOTETYPEHASH(&_RfqSettlement.CallOpts)
}

// AccountLedger is a free data retrieval call binding the contract method 0x5defa55e.
//
// Solidity: function accountLedger() view returns(address)
func (_RfqSettlement *RfqSettlementCaller) AccountLedger(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "accountLedger")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AccountLedger is a free data retrieval call binding the contract method 0x5defa55e.
//
// Solidity: function accountLedger() view returns(address)
func (_RfqSettlement *RfqSettlementSession) AccountLedger() (common.Address, error) {
	return _RfqSettlement.Contract.AccountLedger(&_RfqSettlement.CallOpts)
}

// AccountLedger is a free data retrieval call binding the contract method 0x5defa55e.
//
// Solidity: function accountLedger() view returns(address)
func (_RfqSettlement *RfqSettlementCallerSession) AccountLedger() (common.Address, error) {
	return _RfqSettlement.Contract.AccountLedger(&_RfqSettlement.CallOpts)
}

// ComputeQuoteStructHash is a free data retrieval call binding the contract method 0x7b539e79.
//
// Solidity: function computeQuoteStructHash((bytes32,address,address,address,address,uint256,uint256,uint256,uint64) quote, (bytes32,bytes32,address,address,uint256,uint256)[] slices) pure returns(bytes32)
func (_RfqSettlement *RfqSettlementCaller) ComputeQuoteStructHash(opts *bind.CallOpts, quote RfqSettlementRfqQuote, slices []RfqSettlementQuoteSlice) ([32]byte, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "computeQuoteStructHash", quote, slices)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ComputeQuoteStructHash is a free data retrieval call binding the contract method 0x7b539e79.
//
// Solidity: function computeQuoteStructHash((bytes32,address,address,address,address,uint256,uint256,uint256,uint64) quote, (bytes32,bytes32,address,address,uint256,uint256)[] slices) pure returns(bytes32)
func (_RfqSettlement *RfqSettlementSession) ComputeQuoteStructHash(quote RfqSettlementRfqQuote, slices []RfqSettlementQuoteSlice) ([32]byte, error) {
	return _RfqSettlement.Contract.ComputeQuoteStructHash(&_RfqSettlement.CallOpts, quote, slices)
}

// ComputeQuoteStructHash is a free data retrieval call binding the contract method 0x7b539e79.
//
// Solidity: function computeQuoteStructHash((bytes32,address,address,address,address,uint256,uint256,uint256,uint64) quote, (bytes32,bytes32,address,address,uint256,uint256)[] slices) pure returns(bytes32)
func (_RfqSettlement *RfqSettlementCallerSession) ComputeQuoteStructHash(quote RfqSettlementRfqQuote, slices []RfqSettlementQuoteSlice) ([32]byte, error) {
	return _RfqSettlement.Contract.ComputeQuoteStructHash(&_RfqSettlement.CallOpts, quote, slices)
}

// ComputeSliceHash is a free data retrieval call binding the contract method 0x413581ff.
//
// Solidity: function computeSliceHash((bytes32,bytes32,address,address,uint256,uint256) slice) pure returns(bytes32)
func (_RfqSettlement *RfqSettlementCaller) ComputeSliceHash(opts *bind.CallOpts, slice RfqSettlementQuoteSlice) ([32]byte, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "computeSliceHash", slice)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ComputeSliceHash is a free data retrieval call binding the contract method 0x413581ff.
//
// Solidity: function computeSliceHash((bytes32,bytes32,address,address,uint256,uint256) slice) pure returns(bytes32)
func (_RfqSettlement *RfqSettlementSession) ComputeSliceHash(slice RfqSettlementQuoteSlice) ([32]byte, error) {
	return _RfqSettlement.Contract.ComputeSliceHash(&_RfqSettlement.CallOpts, slice)
}

// ComputeSliceHash is a free data retrieval call binding the contract method 0x413581ff.
//
// Solidity: function computeSliceHash((bytes32,bytes32,address,address,uint256,uint256) slice) pure returns(bytes32)
func (_RfqSettlement *RfqSettlementCallerSession) ComputeSliceHash(slice RfqSettlementQuoteSlice) ([32]byte, error) {
	return _RfqSettlement.Contract.ComputeSliceHash(&_RfqSettlement.CallOpts, slice)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_RfqSettlement *RfqSettlementCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "eip712Domain")

	outstruct := new(struct {
		Fields            [1]byte
		Name              string
		Version           string
		ChainId           *big.Int
		VerifyingContract common.Address
		Salt              [32]byte
		Extensions        []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Fields = *abi.ConvertType(out[0], new([1]byte)).(*[1]byte)
	outstruct.Name = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Version = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.ChainId = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.VerifyingContract = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	outstruct.Salt = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)
	outstruct.Extensions = *abi.ConvertType(out[6], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_RfqSettlement *RfqSettlementSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _RfqSettlement.Contract.Eip712Domain(&_RfqSettlement.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_RfqSettlement *RfqSettlementCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _RfqSettlement.Contract.Eip712Domain(&_RfqSettlement.CallOpts)
}

// FeeCollector is a free data retrieval call binding the contract method 0xc415b95c.
//
// Solidity: function feeCollector() view returns(address)
func (_RfqSettlement *RfqSettlementCaller) FeeCollector(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "feeCollector")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeCollector is a free data retrieval call binding the contract method 0xc415b95c.
//
// Solidity: function feeCollector() view returns(address)
func (_RfqSettlement *RfqSettlementSession) FeeCollector() (common.Address, error) {
	return _RfqSettlement.Contract.FeeCollector(&_RfqSettlement.CallOpts)
}

// FeeCollector is a free data retrieval call binding the contract method 0xc415b95c.
//
// Solidity: function feeCollector() view returns(address)
func (_RfqSettlement *RfqSettlementCallerSession) FeeCollector() (common.Address, error) {
	return _RfqSettlement.Contract.FeeCollector(&_RfqSettlement.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_RfqSettlement *RfqSettlementCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_RfqSettlement *RfqSettlementSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _RfqSettlement.Contract.GetRoleAdmin(&_RfqSettlement.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_RfqSettlement *RfqSettlementCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _RfqSettlement.Contract.GetRoleAdmin(&_RfqSettlement.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_RfqSettlement *RfqSettlementCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_RfqSettlement *RfqSettlementSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _RfqSettlement.Contract.HasRole(&_RfqSettlement.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_RfqSettlement *RfqSettlementCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _RfqSettlement.Contract.HasRole(&_RfqSettlement.CallOpts, role, account)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RfqSettlement *RfqSettlementCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RfqSettlement *RfqSettlementSession) Paused() (bool, error) {
	return _RfqSettlement.Contract.Paused(&_RfqSettlement.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RfqSettlement *RfqSettlementCallerSession) Paused() (bool, error) {
	return _RfqSettlement.Contract.Paused(&_RfqSettlement.CallOpts)
}

// QuoteConsumed is a free data retrieval call binding the contract method 0xa3eaa253.
//
// Solidity: function quoteConsumed(bytes32 ) view returns(bool)
func (_RfqSettlement *RfqSettlementCaller) QuoteConsumed(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "quoteConsumed", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// QuoteConsumed is a free data retrieval call binding the contract method 0xa3eaa253.
//
// Solidity: function quoteConsumed(bytes32 ) view returns(bool)
func (_RfqSettlement *RfqSettlementSession) QuoteConsumed(arg0 [32]byte) (bool, error) {
	return _RfqSettlement.Contract.QuoteConsumed(&_RfqSettlement.CallOpts, arg0)
}

// QuoteConsumed is a free data retrieval call binding the contract method 0xa3eaa253.
//
// Solidity: function quoteConsumed(bytes32 ) view returns(bool)
func (_RfqSettlement *RfqSettlementCallerSession) QuoteConsumed(arg0 [32]byte) (bool, error) {
	return _RfqSettlement.Contract.QuoteConsumed(&_RfqSettlement.CallOpts, arg0)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_RfqSettlement *RfqSettlementCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_RfqSettlement *RfqSettlementSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _RfqSettlement.Contract.SupportsInterface(&_RfqSettlement.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_RfqSettlement *RfqSettlementCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _RfqSettlement.Contract.SupportsInterface(&_RfqSettlement.CallOpts, interfaceId)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_RfqSettlement *RfqSettlementCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_RfqSettlement *RfqSettlementSession) Vault() (common.Address, error) {
	return _RfqSettlement.Contract.Vault(&_RfqSettlement.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_RfqSettlement *RfqSettlementCallerSession) Vault() (common.Address, error) {
	return _RfqSettlement.Contract.Vault(&_RfqSettlement.CallOpts)
}

// VerifyQuote is a free data retrieval call binding the contract method 0xf00ea222.
//
// Solidity: function verifyQuote((bytes32,address,address,address,address,uint256,uint256,uint256,uint64) quote, (bytes32,bytes32,address,address,uint256,uint256)[] slices, bytes operatorSig) view returns(bool)
func (_RfqSettlement *RfqSettlementCaller) VerifyQuote(opts *bind.CallOpts, quote RfqSettlementRfqQuote, slices []RfqSettlementQuoteSlice, operatorSig []byte) (bool, error) {
	var out []interface{}
	err := _RfqSettlement.contract.Call(opts, &out, "verifyQuote", quote, slices, operatorSig)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// VerifyQuote is a free data retrieval call binding the contract method 0xf00ea222.
//
// Solidity: function verifyQuote((bytes32,address,address,address,address,uint256,uint256,uint256,uint64) quote, (bytes32,bytes32,address,address,uint256,uint256)[] slices, bytes operatorSig) view returns(bool)
func (_RfqSettlement *RfqSettlementSession) VerifyQuote(quote RfqSettlementRfqQuote, slices []RfqSettlementQuoteSlice, operatorSig []byte) (bool, error) {
	return _RfqSettlement.Contract.VerifyQuote(&_RfqSettlement.CallOpts, quote, slices, operatorSig)
}

// VerifyQuote is a free data retrieval call binding the contract method 0xf00ea222.
//
// Solidity: function verifyQuote((bytes32,address,address,address,address,uint256,uint256,uint256,uint64) quote, (bytes32,bytes32,address,address,uint256,uint256)[] slices, bytes operatorSig) view returns(bool)
func (_RfqSettlement *RfqSettlementCallerSession) VerifyQuote(quote RfqSettlementRfqQuote, slices []RfqSettlementQuoteSlice, operatorSig []byte) (bool, error) {
	return _RfqSettlement.Contract.VerifyQuote(&_RfqSettlement.CallOpts, quote, slices, operatorSig)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_RfqSettlement *RfqSettlementTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RfqSettlement.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_RfqSettlement *RfqSettlementSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RfqSettlement.Contract.GrantRole(&_RfqSettlement.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_RfqSettlement *RfqSettlementTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RfqSettlement.Contract.GrantRole(&_RfqSettlement.TransactOpts, role, account)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_RfqSettlement *RfqSettlementTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RfqSettlement.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_RfqSettlement *RfqSettlementSession) Pause() (*types.Transaction, error) {
	return _RfqSettlement.Contract.Pause(&_RfqSettlement.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_RfqSettlement *RfqSettlementTransactorSession) Pause() (*types.Transaction, error) {
	return _RfqSettlement.Contract.Pause(&_RfqSettlement.TransactOpts)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_RfqSettlement *RfqSettlementTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _RfqSettlement.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_RfqSettlement *RfqSettlementSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _RfqSettlement.Contract.RenounceRole(&_RfqSettlement.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_RfqSettlement *RfqSettlementTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _RfqSettlement.Contract.RenounceRole(&_RfqSettlement.TransactOpts, role, callerConfirmation)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_RfqSettlement *RfqSettlementTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RfqSettlement.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_RfqSettlement *RfqSettlementSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RfqSettlement.Contract.RevokeRole(&_RfqSettlement.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_RfqSettlement *RfqSettlementTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RfqSettlement.Contract.RevokeRole(&_RfqSettlement.TransactOpts, role, account)
}

// SetFeeCollector is a paid mutator transaction binding the contract method 0xa42dce80.
//
// Solidity: function setFeeCollector(address newFeeCollector) returns()
func (_RfqSettlement *RfqSettlementTransactor) SetFeeCollector(opts *bind.TransactOpts, newFeeCollector common.Address) (*types.Transaction, error) {
	return _RfqSettlement.contract.Transact(opts, "setFeeCollector", newFeeCollector)
}

// SetFeeCollector is a paid mutator transaction binding the contract method 0xa42dce80.
//
// Solidity: function setFeeCollector(address newFeeCollector) returns()
func (_RfqSettlement *RfqSettlementSession) SetFeeCollector(newFeeCollector common.Address) (*types.Transaction, error) {
	return _RfqSettlement.Contract.SetFeeCollector(&_RfqSettlement.TransactOpts, newFeeCollector)
}

// SetFeeCollector is a paid mutator transaction binding the contract method 0xa42dce80.
//
// Solidity: function setFeeCollector(address newFeeCollector) returns()
func (_RfqSettlement *RfqSettlementTransactorSession) SetFeeCollector(newFeeCollector common.Address) (*types.Transaction, error) {
	return _RfqSettlement.Contract.SetFeeCollector(&_RfqSettlement.TransactOpts, newFeeCollector)
}

// SettleRfqQuote is a paid mutator transaction binding the contract method 0xfff6fce5.
//
// Solidity: function settleRfqQuote((bytes32,address,address,address,address,uint256,uint256,uint256,uint64) quote, (bytes32,bytes32,address,address,uint256,uint256)[] slices, bytes operatorSig) returns()
func (_RfqSettlement *RfqSettlementTransactor) SettleRfqQuote(opts *bind.TransactOpts, quote RfqSettlementRfqQuote, slices []RfqSettlementQuoteSlice, operatorSig []byte) (*types.Transaction, error) {
	return _RfqSettlement.contract.Transact(opts, "settleRfqQuote", quote, slices, operatorSig)
}

// SettleRfqQuote is a paid mutator transaction binding the contract method 0xfff6fce5.
//
// Solidity: function settleRfqQuote((bytes32,address,address,address,address,uint256,uint256,uint256,uint64) quote, (bytes32,bytes32,address,address,uint256,uint256)[] slices, bytes operatorSig) returns()
func (_RfqSettlement *RfqSettlementSession) SettleRfqQuote(quote RfqSettlementRfqQuote, slices []RfqSettlementQuoteSlice, operatorSig []byte) (*types.Transaction, error) {
	return _RfqSettlement.Contract.SettleRfqQuote(&_RfqSettlement.TransactOpts, quote, slices, operatorSig)
}

// SettleRfqQuote is a paid mutator transaction binding the contract method 0xfff6fce5.
//
// Solidity: function settleRfqQuote((bytes32,address,address,address,address,uint256,uint256,uint256,uint64) quote, (bytes32,bytes32,address,address,uint256,uint256)[] slices, bytes operatorSig) returns()
func (_RfqSettlement *RfqSettlementTransactorSession) SettleRfqQuote(quote RfqSettlementRfqQuote, slices []RfqSettlementQuoteSlice, operatorSig []byte) (*types.Transaction, error) {
	return _RfqSettlement.Contract.SettleRfqQuote(&_RfqSettlement.TransactOpts, quote, slices, operatorSig)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_RfqSettlement *RfqSettlementTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RfqSettlement.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_RfqSettlement *RfqSettlementSession) Unpause() (*types.Transaction, error) {
	return _RfqSettlement.Contract.Unpause(&_RfqSettlement.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_RfqSettlement *RfqSettlementTransactorSession) Unpause() (*types.Transaction, error) {
	return _RfqSettlement.Contract.Unpause(&_RfqSettlement.TransactOpts)
}

// RfqSettlementEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the RfqSettlement contract.
type RfqSettlementEIP712DomainChangedIterator struct {
	Event *RfqSettlementEIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *RfqSettlementEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RfqSettlementEIP712DomainChanged)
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
		it.Event = new(RfqSettlementEIP712DomainChanged)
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
func (it *RfqSettlementEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RfqSettlementEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RfqSettlementEIP712DomainChanged represents a EIP712DomainChanged event raised by the RfqSettlement contract.
type RfqSettlementEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_RfqSettlement *RfqSettlementFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*RfqSettlementEIP712DomainChangedIterator, error) {

	logs, sub, err := _RfqSettlement.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &RfqSettlementEIP712DomainChangedIterator{contract: _RfqSettlement.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_RfqSettlement *RfqSettlementFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *RfqSettlementEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _RfqSettlement.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RfqSettlementEIP712DomainChanged)
				if err := _RfqSettlement.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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

// ParseEIP712DomainChanged is a log parse operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_RfqSettlement *RfqSettlementFilterer) ParseEIP712DomainChanged(log types.Log) (*RfqSettlementEIP712DomainChanged, error) {
	event := new(RfqSettlementEIP712DomainChanged)
	if err := _RfqSettlement.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RfqSettlementFeeCollectorSetIterator is returned from FilterFeeCollectorSet and is used to iterate over the raw logs and unpacked data for FeeCollectorSet events raised by the RfqSettlement contract.
type RfqSettlementFeeCollectorSetIterator struct {
	Event *RfqSettlementFeeCollectorSet // Event containing the contract specifics and raw log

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
func (it *RfqSettlementFeeCollectorSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RfqSettlementFeeCollectorSet)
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
		it.Event = new(RfqSettlementFeeCollectorSet)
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
func (it *RfqSettlementFeeCollectorSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RfqSettlementFeeCollectorSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RfqSettlementFeeCollectorSet represents a FeeCollectorSet event raised by the RfqSettlement contract.
type RfqSettlementFeeCollectorSet struct {
	PreviousFeeCollector common.Address
	NewFeeCollector      common.Address
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterFeeCollectorSet is a free log retrieval operation binding the contract event 0x089588e3f10370c99a6f74177eacb5361ba90e1b70a123bfeccb6619c21cd721.
//
// Solidity: event FeeCollectorSet(address indexed previousFeeCollector, address indexed newFeeCollector)
func (_RfqSettlement *RfqSettlementFilterer) FilterFeeCollectorSet(opts *bind.FilterOpts, previousFeeCollector []common.Address, newFeeCollector []common.Address) (*RfqSettlementFeeCollectorSetIterator, error) {

	var previousFeeCollectorRule []interface{}
	for _, previousFeeCollectorItem := range previousFeeCollector {
		previousFeeCollectorRule = append(previousFeeCollectorRule, previousFeeCollectorItem)
	}
	var newFeeCollectorRule []interface{}
	for _, newFeeCollectorItem := range newFeeCollector {
		newFeeCollectorRule = append(newFeeCollectorRule, newFeeCollectorItem)
	}

	logs, sub, err := _RfqSettlement.contract.FilterLogs(opts, "FeeCollectorSet", previousFeeCollectorRule, newFeeCollectorRule)
	if err != nil {
		return nil, err
	}
	return &RfqSettlementFeeCollectorSetIterator{contract: _RfqSettlement.contract, event: "FeeCollectorSet", logs: logs, sub: sub}, nil
}

// WatchFeeCollectorSet is a free log subscription operation binding the contract event 0x089588e3f10370c99a6f74177eacb5361ba90e1b70a123bfeccb6619c21cd721.
//
// Solidity: event FeeCollectorSet(address indexed previousFeeCollector, address indexed newFeeCollector)
func (_RfqSettlement *RfqSettlementFilterer) WatchFeeCollectorSet(opts *bind.WatchOpts, sink chan<- *RfqSettlementFeeCollectorSet, previousFeeCollector []common.Address, newFeeCollector []common.Address) (event.Subscription, error) {

	var previousFeeCollectorRule []interface{}
	for _, previousFeeCollectorItem := range previousFeeCollector {
		previousFeeCollectorRule = append(previousFeeCollectorRule, previousFeeCollectorItem)
	}
	var newFeeCollectorRule []interface{}
	for _, newFeeCollectorItem := range newFeeCollector {
		newFeeCollectorRule = append(newFeeCollectorRule, newFeeCollectorItem)
	}

	logs, sub, err := _RfqSettlement.contract.WatchLogs(opts, "FeeCollectorSet", previousFeeCollectorRule, newFeeCollectorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RfqSettlementFeeCollectorSet)
				if err := _RfqSettlement.contract.UnpackLog(event, "FeeCollectorSet", log); err != nil {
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

// ParseFeeCollectorSet is a log parse operation binding the contract event 0x089588e3f10370c99a6f74177eacb5361ba90e1b70a123bfeccb6619c21cd721.
//
// Solidity: event FeeCollectorSet(address indexed previousFeeCollector, address indexed newFeeCollector)
func (_RfqSettlement *RfqSettlementFilterer) ParseFeeCollectorSet(log types.Log) (*RfqSettlementFeeCollectorSet, error) {
	event := new(RfqSettlementFeeCollectorSet)
	if err := _RfqSettlement.contract.UnpackLog(event, "FeeCollectorSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RfqSettlementPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the RfqSettlement contract.
type RfqSettlementPausedIterator struct {
	Event *RfqSettlementPaused // Event containing the contract specifics and raw log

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
func (it *RfqSettlementPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RfqSettlementPaused)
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
		it.Event = new(RfqSettlementPaused)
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
func (it *RfqSettlementPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RfqSettlementPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RfqSettlementPaused represents a Paused event raised by the RfqSettlement contract.
type RfqSettlementPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RfqSettlement *RfqSettlementFilterer) FilterPaused(opts *bind.FilterOpts) (*RfqSettlementPausedIterator, error) {

	logs, sub, err := _RfqSettlement.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &RfqSettlementPausedIterator{contract: _RfqSettlement.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RfqSettlement *RfqSettlementFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *RfqSettlementPaused) (event.Subscription, error) {

	logs, sub, err := _RfqSettlement.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RfqSettlementPaused)
				if err := _RfqSettlement.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RfqSettlement *RfqSettlementFilterer) ParsePaused(log types.Log) (*RfqSettlementPaused, error) {
	event := new(RfqSettlementPaused)
	if err := _RfqSettlement.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RfqSettlementRfqFilledIterator is returned from FilterRfqFilled and is used to iterate over the raw logs and unpacked data for RfqFilled events raised by the RfqSettlement contract.
type RfqSettlementRfqFilledIterator struct {
	Event *RfqSettlementRfqFilled // Event containing the contract specifics and raw log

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
func (it *RfqSettlementRfqFilledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RfqSettlementRfqFilled)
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
		it.Event = new(RfqSettlementRfqFilled)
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
func (it *RfqSettlementRfqFilledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RfqSettlementRfqFilledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RfqSettlementRfqFilled represents a RfqFilled event raised by the RfqSettlement contract.
type RfqSettlementRfqFilled struct {
	QuoteId    [32]byte
	Taker      common.Address
	Recipient  common.Address
	SellToken  common.Address
	BuyToken   common.Address
	SellAmount *big.Int
	BuyAmount  *big.Int
	FeeAmount  *big.Int
	SliceCount *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterRfqFilled is a free log retrieval operation binding the contract event 0x0ab95f2505ef78a1f6698db75bfa915543aba92b21205aba83adf3a77c59100c.
//
// Solidity: event RfqFilled(bytes32 indexed quoteId, address indexed taker, address indexed recipient, address sellToken, address buyToken, uint256 sellAmount, uint256 buyAmount, uint256 feeAmount, uint256 sliceCount)
func (_RfqSettlement *RfqSettlementFilterer) FilterRfqFilled(opts *bind.FilterOpts, quoteId [][32]byte, taker []common.Address, recipient []common.Address) (*RfqSettlementRfqFilledIterator, error) {

	var quoteIdRule []interface{}
	for _, quoteIdItem := range quoteId {
		quoteIdRule = append(quoteIdRule, quoteIdItem)
	}
	var takerRule []interface{}
	for _, takerItem := range taker {
		takerRule = append(takerRule, takerItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _RfqSettlement.contract.FilterLogs(opts, "RfqFilled", quoteIdRule, takerRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &RfqSettlementRfqFilledIterator{contract: _RfqSettlement.contract, event: "RfqFilled", logs: logs, sub: sub}, nil
}

// WatchRfqFilled is a free log subscription operation binding the contract event 0x0ab95f2505ef78a1f6698db75bfa915543aba92b21205aba83adf3a77c59100c.
//
// Solidity: event RfqFilled(bytes32 indexed quoteId, address indexed taker, address indexed recipient, address sellToken, address buyToken, uint256 sellAmount, uint256 buyAmount, uint256 feeAmount, uint256 sliceCount)
func (_RfqSettlement *RfqSettlementFilterer) WatchRfqFilled(opts *bind.WatchOpts, sink chan<- *RfqSettlementRfqFilled, quoteId [][32]byte, taker []common.Address, recipient []common.Address) (event.Subscription, error) {

	var quoteIdRule []interface{}
	for _, quoteIdItem := range quoteId {
		quoteIdRule = append(quoteIdRule, quoteIdItem)
	}
	var takerRule []interface{}
	for _, takerItem := range taker {
		takerRule = append(takerRule, takerItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _RfqSettlement.contract.WatchLogs(opts, "RfqFilled", quoteIdRule, takerRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RfqSettlementRfqFilled)
				if err := _RfqSettlement.contract.UnpackLog(event, "RfqFilled", log); err != nil {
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

// ParseRfqFilled is a log parse operation binding the contract event 0x0ab95f2505ef78a1f6698db75bfa915543aba92b21205aba83adf3a77c59100c.
//
// Solidity: event RfqFilled(bytes32 indexed quoteId, address indexed taker, address indexed recipient, address sellToken, address buyToken, uint256 sellAmount, uint256 buyAmount, uint256 feeAmount, uint256 sliceCount)
func (_RfqSettlement *RfqSettlementFilterer) ParseRfqFilled(log types.Log) (*RfqSettlementRfqFilled, error) {
	event := new(RfqSettlementRfqFilled)
	if err := _RfqSettlement.contract.UnpackLog(event, "RfqFilled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RfqSettlementRfqSliceSettledIterator is returned from FilterRfqSliceSettled and is used to iterate over the raw logs and unpacked data for RfqSliceSettled events raised by the RfqSettlement contract.
type RfqSettlementRfqSliceSettledIterator struct {
	Event *RfqSettlementRfqSliceSettled // Event containing the contract specifics and raw log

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
func (it *RfqSettlementRfqSliceSettledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RfqSettlementRfqSliceSettled)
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
		it.Event = new(RfqSettlementRfqSliceSettled)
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
func (it *RfqSettlementRfqSliceSettledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RfqSettlementRfqSliceSettledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RfqSettlementRfqSliceSettled represents a RfqSliceSettled event raised by the RfqSettlement contract.
type RfqSettlementRfqSliceSettled struct {
	QuoteId       [32]byte
	ReservationId [32]byte
	OrderId       [32]byte
	Maker         common.Address
	Recipient     common.Address
	SellToken     common.Address
	BuyToken      common.Address
	InputAmount   *big.Int
	OutputAmount  *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRfqSliceSettled is a free log retrieval operation binding the contract event 0xc7846598ef436c25c424ae789a3558828deb3ec01c9d74fc74885bf228126f4a.
//
// Solidity: event RfqSliceSettled(bytes32 indexed quoteId, bytes32 indexed reservationId, bytes32 indexed orderId, address maker, address recipient, address sellToken, address buyToken, uint256 inputAmount, uint256 outputAmount)
func (_RfqSettlement *RfqSettlementFilterer) FilterRfqSliceSettled(opts *bind.FilterOpts, quoteId [][32]byte, reservationId [][32]byte, orderId [][32]byte) (*RfqSettlementRfqSliceSettledIterator, error) {

	var quoteIdRule []interface{}
	for _, quoteIdItem := range quoteId {
		quoteIdRule = append(quoteIdRule, quoteIdItem)
	}
	var reservationIdRule []interface{}
	for _, reservationIdItem := range reservationId {
		reservationIdRule = append(reservationIdRule, reservationIdItem)
	}
	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}

	logs, sub, err := _RfqSettlement.contract.FilterLogs(opts, "RfqSliceSettled", quoteIdRule, reservationIdRule, orderIdRule)
	if err != nil {
		return nil, err
	}
	return &RfqSettlementRfqSliceSettledIterator{contract: _RfqSettlement.contract, event: "RfqSliceSettled", logs: logs, sub: sub}, nil
}

// WatchRfqSliceSettled is a free log subscription operation binding the contract event 0xc7846598ef436c25c424ae789a3558828deb3ec01c9d74fc74885bf228126f4a.
//
// Solidity: event RfqSliceSettled(bytes32 indexed quoteId, bytes32 indexed reservationId, bytes32 indexed orderId, address maker, address recipient, address sellToken, address buyToken, uint256 inputAmount, uint256 outputAmount)
func (_RfqSettlement *RfqSettlementFilterer) WatchRfqSliceSettled(opts *bind.WatchOpts, sink chan<- *RfqSettlementRfqSliceSettled, quoteId [][32]byte, reservationId [][32]byte, orderId [][32]byte) (event.Subscription, error) {

	var quoteIdRule []interface{}
	for _, quoteIdItem := range quoteId {
		quoteIdRule = append(quoteIdRule, quoteIdItem)
	}
	var reservationIdRule []interface{}
	for _, reservationIdItem := range reservationId {
		reservationIdRule = append(reservationIdRule, reservationIdItem)
	}
	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}

	logs, sub, err := _RfqSettlement.contract.WatchLogs(opts, "RfqSliceSettled", quoteIdRule, reservationIdRule, orderIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RfqSettlementRfqSliceSettled)
				if err := _RfqSettlement.contract.UnpackLog(event, "RfqSliceSettled", log); err != nil {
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

// ParseRfqSliceSettled is a log parse operation binding the contract event 0xc7846598ef436c25c424ae789a3558828deb3ec01c9d74fc74885bf228126f4a.
//
// Solidity: event RfqSliceSettled(bytes32 indexed quoteId, bytes32 indexed reservationId, bytes32 indexed orderId, address maker, address recipient, address sellToken, address buyToken, uint256 inputAmount, uint256 outputAmount)
func (_RfqSettlement *RfqSettlementFilterer) ParseRfqSliceSettled(log types.Log) (*RfqSettlementRfqSliceSettled, error) {
	event := new(RfqSettlementRfqSliceSettled)
	if err := _RfqSettlement.contract.UnpackLog(event, "RfqSliceSettled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RfqSettlementRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the RfqSettlement contract.
type RfqSettlementRoleAdminChangedIterator struct {
	Event *RfqSettlementRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *RfqSettlementRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RfqSettlementRoleAdminChanged)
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
		it.Event = new(RfqSettlementRoleAdminChanged)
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
func (it *RfqSettlementRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RfqSettlementRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RfqSettlementRoleAdminChanged represents a RoleAdminChanged event raised by the RfqSettlement contract.
type RfqSettlementRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_RfqSettlement *RfqSettlementFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*RfqSettlementRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _RfqSettlement.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &RfqSettlementRoleAdminChangedIterator{contract: _RfqSettlement.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_RfqSettlement *RfqSettlementFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *RfqSettlementRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _RfqSettlement.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RfqSettlementRoleAdminChanged)
				if err := _RfqSettlement.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_RfqSettlement *RfqSettlementFilterer) ParseRoleAdminChanged(log types.Log) (*RfqSettlementRoleAdminChanged, error) {
	event := new(RfqSettlementRoleAdminChanged)
	if err := _RfqSettlement.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RfqSettlementRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the RfqSettlement contract.
type RfqSettlementRoleGrantedIterator struct {
	Event *RfqSettlementRoleGranted // Event containing the contract specifics and raw log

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
func (it *RfqSettlementRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RfqSettlementRoleGranted)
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
		it.Event = new(RfqSettlementRoleGranted)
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
func (it *RfqSettlementRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RfqSettlementRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RfqSettlementRoleGranted represents a RoleGranted event raised by the RfqSettlement contract.
type RfqSettlementRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_RfqSettlement *RfqSettlementFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*RfqSettlementRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _RfqSettlement.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &RfqSettlementRoleGrantedIterator{contract: _RfqSettlement.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_RfqSettlement *RfqSettlementFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *RfqSettlementRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _RfqSettlement.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RfqSettlementRoleGranted)
				if err := _RfqSettlement.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_RfqSettlement *RfqSettlementFilterer) ParseRoleGranted(log types.Log) (*RfqSettlementRoleGranted, error) {
	event := new(RfqSettlementRoleGranted)
	if err := _RfqSettlement.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RfqSettlementRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the RfqSettlement contract.
type RfqSettlementRoleRevokedIterator struct {
	Event *RfqSettlementRoleRevoked // Event containing the contract specifics and raw log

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
func (it *RfqSettlementRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RfqSettlementRoleRevoked)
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
		it.Event = new(RfqSettlementRoleRevoked)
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
func (it *RfqSettlementRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RfqSettlementRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RfqSettlementRoleRevoked represents a RoleRevoked event raised by the RfqSettlement contract.
type RfqSettlementRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_RfqSettlement *RfqSettlementFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*RfqSettlementRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _RfqSettlement.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &RfqSettlementRoleRevokedIterator{contract: _RfqSettlement.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_RfqSettlement *RfqSettlementFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *RfqSettlementRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _RfqSettlement.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RfqSettlementRoleRevoked)
				if err := _RfqSettlement.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_RfqSettlement *RfqSettlementFilterer) ParseRoleRevoked(log types.Log) (*RfqSettlementRoleRevoked, error) {
	event := new(RfqSettlementRoleRevoked)
	if err := _RfqSettlement.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RfqSettlementUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the RfqSettlement contract.
type RfqSettlementUnpausedIterator struct {
	Event *RfqSettlementUnpaused // Event containing the contract specifics and raw log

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
func (it *RfqSettlementUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RfqSettlementUnpaused)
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
		it.Event = new(RfqSettlementUnpaused)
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
func (it *RfqSettlementUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RfqSettlementUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RfqSettlementUnpaused represents a Unpaused event raised by the RfqSettlement contract.
type RfqSettlementUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RfqSettlement *RfqSettlementFilterer) FilterUnpaused(opts *bind.FilterOpts) (*RfqSettlementUnpausedIterator, error) {

	logs, sub, err := _RfqSettlement.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &RfqSettlementUnpausedIterator{contract: _RfqSettlement.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RfqSettlement *RfqSettlementFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *RfqSettlementUnpaused) (event.Subscription, error) {

	logs, sub, err := _RfqSettlement.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RfqSettlementUnpaused)
				if err := _RfqSettlement.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RfqSettlement *RfqSettlementFilterer) ParseUnpaused(log types.Log) (*RfqSettlementUnpaused, error) {
	event := new(RfqSettlementUnpaused)
	if err := _RfqSettlement.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
