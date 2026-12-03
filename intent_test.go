// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package privyclient_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/privy-io/go-sdk"
	"github.com/privy-io/go-sdk/internal/testutil"
	"github.com/privy-io/go-sdk/option"
)

func TestIntentListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.List(context.TODO(), privyclient.IntentListParams{
		CreatedByID:          privyclient.String("created_by_id"),
		CurrentUserHasSigned: privyclient.IntentListParamsCurrentUserHasSignedTrue,
		Cursor:               privyclient.String("x"),
		IntentType:           privyclient.IntentTypeConditionSet,
		Limit:                privyclient.Int(1),
		PendingMemberID:      privyclient.String("pending_member_id"),
		ResourceID:           privyclient.String("resource_id"),
		SortBy:               privyclient.IntentListParamsSortByCreatedAtDesc,
		Status:               privyclient.IntentStatusPending,
	})
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentAuthorize(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.Authorize(
		context.TODO(),
		"intent_id",
		privyclient.IntentAuthorizeParams{
			IntentAuthorizeInput: privyclient.IntentAuthorizeInput{
				Signature: "signature",
				Timestamp: 0,
			},
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentNewConditionSetItemsWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.NewConditionSetItems(
		context.TODO(),
		"xxxxxxxxxxxxxxxxxxxxxxxx",
		privyclient.IntentNewConditionSetItemsParams{
			ConditionSetItemsRequestBody: privyclient.ConditionSetItemsRequestBody{privyclient.ConditionSetItemValueInput{
				Value: "x",
				Name:  privyclient.String("x"),
			}},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentNewPolicyRuleWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.NewPolicyRule(
		context.TODO(),
		"policy_id",
		privyclient.IntentNewPolicyRuleParams{
			PolicyRuleRequestBody: privyclient.PolicyRuleRequestBody{
				Action: privyclient.PolicyActionAllow,
				Conditions: []privyclient.PolicyConditionUnion{{
					OfEthereumTransaction: &privyclient.EthereumTransactionCondition{
						Field:       privyclient.EthereumTransactionConditionFieldTo,
						FieldSource: privyclient.EthereumTransactionConditionFieldSourceEthereumTransaction,
						Operator:    privyclient.ConditionOperatorEq,
						Value: privyclient.ConditionValueUnion{
							OfString: privyclient.String("string"),
						},
					},
				}},
				Method: privyclient.PolicyMethodEthSendTransaction,
				Name:   "x",
			},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentDeleteConditionSetWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.DeleteConditionSet(
		context.TODO(),
		"xxxxxxxxxxxxxxxxxxxxxxxx",
		privyclient.IntentDeleteConditionSetParams{
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentDeleteConditionSetItemWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.DeleteConditionSetItem(
		context.TODO(),
		"xxxxxxxxxxxxxxxxxxxxxxxx",
		privyclient.IntentDeleteConditionSetItemParams{
			ConditionSetID:     "xxxxxxxxxxxxxxxxxxxxxxxx",
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentDeleteKeyQuorumWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.DeleteKeyQuorum(
		context.TODO(),
		"key_quorum_id",
		privyclient.IntentDeleteKeyQuorumParams{
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentDeletePolicyWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.DeletePolicy(
		context.TODO(),
		"policy_id",
		privyclient.IntentDeletePolicyParams{
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentDeletePolicyRuleWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.DeletePolicyRule(
		context.TODO(),
		"rule_id",
		privyclient.IntentDeletePolicyRuleParams{
			PolicyID:           "policy_id",
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.Get(context.TODO(), "intent_id")
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentRawSignWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.RawSign(
		context.TODO(),
		"wallet_id",
		privyclient.IntentRawSignParams{
			RawSignInput: privyclient.RawSignInput{
				Params: privyclient.RawSignInputParamsUnion{
					OfRawSignHashs: &privyclient.RawSignHashParams{
						Hash: "string",
					},
				},
			},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentReject(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.Reject(context.TODO(), "intent_id")
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentRpcWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.Rpc(
		context.TODO(),
		"wallet_id",
		privyclient.IntentRpcParams{
			WalletRpcRequestBody: privyclient.WalletRpcRequestBodyUnion{
				OfEthSignTransaction: &privyclient.EthereumSignTransactionRpcInput{
					Method: privyclient.EthereumSignTransactionRpcInputMethodEthSignTransaction,
					Params: privyclient.EthereumSignTransactionRpcInputParams{
						Transaction: privyclient.UnsignedEthereumTransactionUnion{
							OfUnsignedStandardEthereumTransaction: &privyclient.UnsignedStandardEthereumTransaction{
								AuthorizationList: []privyclient.EthereumSign7702Authorization{{
									ChainID: privyclient.QuantityUnion{
										OfString: privyclient.String("string"),
									},
									Contract: "contract",
									Nonce: privyclient.QuantityUnion{
										OfString: privyclient.String("string"),
									},
									R:       "string",
									S:       "string",
									YParity: 0,
								}},
								ChainID: privyclient.QuantityUnion{
									OfString: privyclient.String("string"),
								},
								Data: privyclient.String("string"),
								From: privyclient.String("from"),
								GasLimit: privyclient.QuantityUnion{
									OfString: privyclient.String("string"),
								},
								GasPrice: privyclient.QuantityUnion{
									OfString: privyclient.String("string"),
								},
								MaxFeePerGas: privyclient.QuantityUnion{
									OfString: privyclient.String("string"),
								},
								MaxPriorityFeePerGas: privyclient.QuantityUnion{
									OfString: privyclient.String("string"),
								},
								Nonce: privyclient.QuantityUnion{
									OfString: privyclient.String("string"),
								},
								To:   privyclient.String("to"),
								Type: 0,
								Value: privyclient.QuantityUnion{
									OfString: privyclient.String("string"),
								},
							},
						},
					},
					Address:   privyclient.String("address"),
					ChainType: privyclient.EthereumSignTransactionRpcInputChainTypeEthereum,
					WalletID:  privyclient.String("wallet_id"),
				},
			},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentTransferWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.Transfer(
		context.TODO(),
		"wallet_id",
		privyclient.IntentTransferParams{
			TransferRequestBody: privyclient.TransferRequestBody{
				Destination: privyclient.TokenTransferDestination{
					Address: "0xB00F0759DbeeF5E543Cc3E3B07A6442F5f3928a2",
					Asset:   privyclient.String("asset"),
					Chain:   privyclient.String("chain"),
				},
				Source: privyclient.TokenTransferSourceUnion{
					OfNamedTokenTransferSource: &privyclient.NamedTokenTransferSource{
						Asset:  "ousd",
						Chain:  "tempo",
						Amount: privyclient.String("10.5"),
					},
				},
				Amount:     privyclient.String("10.5"),
				AmountType: privyclient.AmountTypeExactInput,
				CustodyOptions: privyclient.TransferCustodyOptions{
					Initiation: privyclient.TransferInitiation{
						Attestations: privyclient.TransferInitiationAttestations{
							Sca: privyclient.TransferScaAttestation{
								Outcome: privyclient.TransferScaOutcomeNotApplicable,
								AuthFactors: []privyclient.TransferScaAuthFactor{{
									AuthenticatedAt: time.Now(),
									Category:        privyclient.TransferScaAuthFactorCategoryPossession,
									Reference:       "auth_event_123",
								}, {
									AuthenticatedAt: time.Now(),
									Category:        privyclient.TransferScaAuthFactorCategoryKnowledge,
									Reference:       "auth_event_456",
								}},
							},
						},
						Channel:    privyclient.TransferInitiationChannelOtherMobilePayment,
						Subchannel: privyclient.TransferInitiationSubchannelRemote,
					},
				},
				FeeConfiguration: privyclient.FeeConfiguration{
					Type:  privyclient.FeeConfigurationTypeTotalFeeBps,
					Value: 50,
				},
				Nonce:       privyclient.String("xxxxxxxxxxxxxxxxxxxxxxxx"),
				ReferenceID: privyclient.String("x"),
				SlippageBps: privyclient.Int(0),
			},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentUpdateConditionSetItemWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.UpdateConditionSetItem(
		context.TODO(),
		"xxxxxxxxxxxxxxxxxxxxxxxx",
		privyclient.IntentUpdateConditionSetItemParams{
			ConditionSetID: "xxxxxxxxxxxxxxxxxxxxxxxx",
			UpdateConditionSetItemRequestBody: privyclient.UpdateConditionSetItemRequestBody{
				Name:  privyclient.String("x"),
				Value: privyclient.String("x"),
			},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentUpdateConditionSetItemsWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.UpdateConditionSetItems(
		context.TODO(),
		"xxxxxxxxxxxxxxxxxxxxxxxx",
		privyclient.IntentUpdateConditionSetItemsParams{
			ConditionSetItemsRequestBody: privyclient.ConditionSetItemsRequestBody{privyclient.ConditionSetItemValueInput{
				Value: "x",
				Name:  privyclient.String("x"),
			}},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentUpdateKeyQuorumWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.UpdateKeyQuorum(
		context.TODO(),
		"key_quorum_id",
		privyclient.IntentUpdateKeyQuorumParams{
			KeyQuorumUpdateRequestBody: privyclient.KeyQuorumUpdateRequestBody{
				AuthorizationThreshold: privyclient.Int(0),
				DisplayName:            privyclient.String("display_name"),
				KeyQuorumIDs:           []string{"string"},
				PublicKeys:             []string{"string"},
				UserIDs:                []string{"string"},
			},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentUpdatePolicyWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.UpdatePolicy(
		context.TODO(),
		"policy_id",
		privyclient.IntentUpdatePolicyParams{
			Name: privyclient.String("x"),
			Owner: privyclient.OwnerInputUnion{
				OfOwnerInputUser: &privyclient.OwnerInputUser{
					UserID: "user_id",
				},
			},
			OwnerID: privyclient.String("string"),
			Rules: []privyclient.PolicyRuleRequestBody{{
				Action: privyclient.PolicyActionAllow,
				Conditions: []privyclient.PolicyConditionUnion{{
					OfEthereumTransaction: &privyclient.EthereumTransactionCondition{
						Field:       privyclient.EthereumTransactionConditionFieldTo,
						FieldSource: privyclient.EthereumTransactionConditionFieldSourceEthereumTransaction,
						Operator:    privyclient.ConditionOperatorEq,
						Value: privyclient.ConditionValueUnion{
							OfString: privyclient.String("string"),
						},
					},
				}},
				Method: privyclient.PolicyMethodEthSendTransaction,
				Name:   "x",
			}},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentUpdatePolicyRuleWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.UpdatePolicyRule(
		context.TODO(),
		"rule_id",
		privyclient.IntentUpdatePolicyRuleParams{
			PolicyID: "policy_id",
			PolicyRuleRequestBody: privyclient.PolicyRuleRequestBody{
				Action: privyclient.PolicyActionAllow,
				Conditions: []privyclient.PolicyConditionUnion{{
					OfEthereumTransaction: &privyclient.EthereumTransactionCondition{
						Field:       privyclient.EthereumTransactionConditionFieldTo,
						FieldSource: privyclient.EthereumTransactionConditionFieldSourceEthereumTransaction,
						Operator:    privyclient.ConditionOperatorEq,
						Value: privyclient.ConditionValueUnion{
							OfString: privyclient.String("string"),
						},
					},
				}},
				Method: privyclient.PolicyMethodEthSendTransaction,
				Name:   "x",
			},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIntentUpdateWalletWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := privyclient.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAppID("My App ID"),
		option.WithAppSecret("My App Secret"),
	)
	_, err := client.Intents.UpdateWallet(
		context.TODO(),
		"wallet_id",
		privyclient.IntentUpdateWalletParams{
			WalletUpdateRequestBody: privyclient.WalletUpdateRequestBody{
				AdditionalSigners: privyclient.AdditionalSignerInput{privyclient.AdditionalSignerItemInput{
					SignerID:          "string",
					OverridePolicyIDs: privyclient.PolicyInput{"xxxxxxxxxxxxxxxxxxxxxxxx"},
				}},
				DisplayName: privyclient.String("display_name"),
				ExternalID:  privyclient.String("external_id"),
				Owner: privyclient.OwnerInputUnion{
					OfOwnerInputUser: &privyclient.OwnerInputUser{
						UserID: "user_id",
					},
				},
				OwnerID:   privyclient.String("string"),
				PolicyIDs: privyclient.PolicyInput{"xxxxxxxxxxxxxxxxxxxxxxxx"},
			},
			PrivyRequestExpiry: privyclient.String("privy-request-expiry"),
		},
	)
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
