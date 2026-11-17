// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package privyclient_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	privyclient "github.com/privy-io/go-sdk"
	"github.com/privy-io/go-sdk/internal/testutil"
	"github.com/privy-io/go-sdk/option"
)

func TestWalletNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.New(context.TODO(), privyclient.WalletNewParams{
		ChainType: privyclient.WalletChainTypeEthereum,
		AdditionalSigners: privyclient.AdditionalSignerInput{privyclient.AdditionalSignerItemInput{
			SignerID:          "string",
			OverridePolicyIDs: privyclient.PolicyInput{"xxxxxxxxxxxxxxxxxxxxxxxx"},
		}},
		Derivation: privyclient.DerivationInput{
			WalletID: "wallet_id",
		},
		DisplayName: privyclient.String("display_name"),
		Entity: privyclient.WalletEntityAssignmentRequestBody{
			ID:   "jorpjo4rfxj62nx1itt8y1zt",
			Type: privyclient.WalletEntityTypeUser,
		},
		ExternalID: privyclient.String("my-order-123"),
		Owner: privyclient.OwnerInputUnion{
			OfOwnerInputUser: &privyclient.OwnerInputUser{
				UserID: "user_id",
			},
		},
		OwnerID:             privyclient.String("string"),
		PolicyIDs:           privyclient.PolicyInput{"xxxxxxxxxxxxxxxxxxxxxxxx"},
		PrivyIdempotencyKey: privyclient.String("privy-idempotency-key"),
	})
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWalletUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.Update(
		context.TODO(),
		"wallet_id",
		privyclient.WalletUpdateParams{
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
				PolicyIDs: privyclient.PolicyInput{"tb54eps4z44ed0jepousxi4n"},
			},
			PrivyAuthorizationSignature: privyclient.String("privy-authorization-signature"),
			PrivyRequestExpiry:          privyclient.String("privy-request-expiry"),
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

func TestWalletListWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.List(context.TODO(), privyclient.WalletListParams{
		Address:          privyclient.String("string"),
		AuthorizationKey: privyclient.String("s=-/fw-L-+N\n"),
		ChainType:        privyclient.WalletChainTypeEthereum,
		Cursor:           privyclient.String("x"),
		EntityID:         privyclient.String("entity_id"),
		ExternalID:       privyclient.String("external_id"),
		IncludeArchived:  privyclient.Bool(true),
		Limit:            privyclient.Int(1),
		UserID:           privyclient.String("user_id"),
	})
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWalletInitImport(t *testing.T) {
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
	_, err := client.Wallets.InitImport(context.TODO(), privyclient.WalletInitImportParams{
		OfPrivateKey: &privyclient.PrivateKeyInitInput{
			Address:        "0xF1DBff66C993EE895C8cb176c30b07A559d76496",
			ChainType:      privyclient.WalletImportSupportedChainsEthereum,
			EncryptionType: privyclient.HpkeEncryptionHpke,
			EntropyType:    privyclient.PrivateKeyInitInputEntropyTypePrivateKey,
		},
	})
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWalletSubmitImportWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.SubmitImport(context.TODO(), privyclient.WalletSubmitImportParams{
		Wallet: privyclient.WalletSubmitImportParamsWalletUnion{
			OfPrivateKey: &privyclient.PrivateKeySubmitInput{
				Address:         "0xF1DBff66C993EE895C8cb176c30b07A559d76496",
				ChainType:       privyclient.WalletImportSupportedChainsEthereum,
				Ciphertext:      "PRoRXygG+YYSDBXjCopNYZmx8Z6nvdl1D0lpePTYZdZI2VGfK+LkFt+GlEJqdoi9",
				EncapsulatedKey: "BOhR6xITDt5THJawHHJKrKdI9CBr2M/SDWzZZAaOW4gCMsSpC65U007WyKiwuuOVAo1BNm4YgcBBROuMmyIZXZk=",
				EncryptionType:  privyclient.HpkeEncryptionHpke,
				EntropyType:     privyclient.PrivateKeySubmitInputEntropyTypePrivateKey,
				HpkeConfig: privyclient.HpkeImportConfig{
					Aad:           privyclient.String("aad"),
					AeadAlgorithm: privyclient.HpkeAeadAlgorithmChacha20Poly1305,
					Info:          privyclient.String("info"),
				},
			},
		},
		AdditionalSigners: privyclient.AdditionalSignerInput{privyclient.AdditionalSignerItemInput{
			SignerID:          "string",
			OverridePolicyIDs: privyclient.PolicyInput{"xxxxxxxxxxxxxxxxxxxxxxxx"},
		}},
		DisplayName: privyclient.String("display_name"),
		Entity: privyclient.WalletEntityAssignmentRequestBody{
			ID:   "jorpjo4rfxj62nx1itt8y1zt",
			Type: privyclient.WalletEntityTypeUser,
		},
		ExternalID: privyclient.String("external_id"),
		Owner: privyclient.OwnerInputUnion{
			OfOwnerInputUser: &privyclient.OwnerInputUser{
				UserID: "user_id",
			},
		},
		OwnerID:   privyclient.String("rkiz0ivz254drv1xw982v3jq"),
		PolicyIDs: privyclient.PolicyInput{"xxxxxxxxxxxxxxxxxxxxxxxx"},
	})
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWalletArchive(t *testing.T) {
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
	_, err := client.Wallets.Archive(context.TODO(), "wallet_id")
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWalletAssignEntity(t *testing.T) {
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
	_, err := client.Wallets.AssignEntity(
		context.TODO(),
		"wallet_id",
		privyclient.WalletAssignEntityParams{
			WalletEntityAssignmentRequestBody: privyclient.WalletEntityAssignmentRequestBody{
				ID:   "jorpjo4rfxj62nx1itt8y1zt",
				Type: privyclient.WalletEntityTypeUser,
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

func TestWalletAttachAutomationsWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.AttachAutomations(
		context.TODO(),
		"wallet_id",
		privyclient.WalletAttachAutomationsParams{
			AttachWalletAutomationRequestBody: privyclient.AttachWalletAutomationRequestBody{
				AutomationIDs: []string{"x"},
				Params: privyclient.SwapAttachmentParams{
					DestinationAddress: "x",
				},
			},
			PrivyAuthorizationSignature: privyclient.String("privy-authorization-signature"),
			PrivyRequestExpiry:          privyclient.String("privy-request-expiry"),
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

func TestWalletAuthenticateWithJwtWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.AuthenticateWithJwt(context.TODO(), privyclient.WalletAuthenticateWithJwtParams{
		WalletAuthenticateRequestBody: privyclient.WalletAuthenticateRequestBody{
			EncryptionType:     privyclient.WalletAuthenticateRequestBodyEncryptionTypeHpke,
			RecipientPublicKey: "DAQcDQgAEx4aoeD72yykviK+fckqE2CItVIGn1rCnvCXZ1HgpOcMEMialRmTrqIK4oZlYd1",
			UserJwt:            "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30",
		},
		MfaToken: privyclient.String("x"),
	})
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWalletNewBatch(t *testing.T) {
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
	_, err := client.Wallets.NewBatch(context.TODO(), privyclient.WalletNewBatchParams{
		WalletBatchCreateInput: privyclient.WalletBatchCreateInput{
			Wallets: []privyclient.WalletBatchItemInput{{
				ChainType: privyclient.WalletChainTypeEthereum,
				AdditionalSigners: privyclient.AdditionalSignerInput{privyclient.AdditionalSignerItemInput{
					SignerID:          "string",
					OverridePolicyIDs: privyclient.PolicyInput{"xxxxxxxxxxxxxxxxxxxxxxxx"},
				}},
				Derivation: privyclient.DerivationInput{
					WalletID: "wallet_id",
				},
				DisplayName: privyclient.String("display_name"),
				Entity: privyclient.WalletEntityAssignmentRequestBody{
					ID:   "jorpjo4rfxj62nx1itt8y1zt",
					Type: privyclient.WalletEntityTypeUser,
				},
				ExternalID: privyclient.String("external_id"),
				Owner: privyclient.OwnerInputUnion{
					OfOwnerInputUser: &privyclient.OwnerInputUser{
						UserID: "user_id",
					},
				},
				OwnerID:   privyclient.String("string"),
				PolicyIDs: []privyclient.PolicyID{"xxxxxxxxxxxxxxxxxxxxxxxx"},
			}, {
				ChainType: privyclient.WalletChainTypeSolana,
				AdditionalSigners: privyclient.AdditionalSignerInput{privyclient.AdditionalSignerItemInput{
					SignerID:          "string",
					OverridePolicyIDs: privyclient.PolicyInput{"xxxxxxxxxxxxxxxxxxxxxxxx"},
				}},
				Derivation: privyclient.DerivationInput{
					WalletID: "wallet_id",
				},
				DisplayName: privyclient.String("display_name"),
				Entity: privyclient.WalletEntityAssignmentRequestBody{
					ID:   "jorpjo4rfxj62nx1itt8y1zt",
					Type: privyclient.WalletEntityTypeUser,
				},
				ExternalID: privyclient.String("external_id"),
				Owner: privyclient.OwnerInputUnion{
					OfOwnerInputUser: &privyclient.OwnerInputUser{
						UserID: "user_id",
					},
				},
				OwnerID:   privyclient.String("string"),
				PolicyIDs: []privyclient.PolicyID{"xxxxxxxxxxxxxxxxxxxxxxxx"},
			}},
		},
	})
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWalletNewWalletsWithRecovery(t *testing.T) {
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
	_, err := client.Wallets.NewWalletsWithRecovery(context.TODO(), privyclient.WalletNewWalletsWithRecoveryParams{
		PrimarySigner: privyclient.WalletNewWalletsWithRecoveryParamsPrimarySigner{
			SubjectID: "cm7oxq1el000e11o8iwp7d0d0",
		},
		RecoveryUser: privyclient.WalletNewWalletsWithRecoveryParamsRecoveryUser{
			LinkedAccounts: []privyclient.WalletNewWalletsWithRecoveryParamsRecoveryUserLinkedAccountUnion{{
				OfEmail: &privyclient.LinkedAccountEmailInput{
					Address: "john@doe.com",
				},
			}},
		},
		Wallets: []privyclient.WalletNewWalletsWithRecoveryParamsWallet{{
			ChainType: privyclient.WalletChainTypeEthereum,
			Derivation: privyclient.DerivationInput{
				WalletID: "wallet_id",
			},
			DisplayName: privyclient.String("display_name"),
			ExternalID:  privyclient.String("external_id"),
			PolicyIDs:   privyclient.PolicyInput{"xxxxxxxxxxxxxxxxxxxxxxxx"},
		}, {
			ChainType: privyclient.WalletChainTypeSolana,
			Derivation: privyclient.DerivationInput{
				WalletID: "wallet_id",
			},
			DisplayName: privyclient.String("display_name"),
			ExternalID:  privyclient.String("external_id"),
			PolicyIDs:   privyclient.PolicyInput{"xxxxxxxxxxxxxxxxxxxxxxxx"},
		}},
	})
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWalletDetachAutomationsWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.DetachAutomations(
		context.TODO(),
		"wallet_id",
		privyclient.WalletDetachAutomationsParams{
			DetachWalletAutomationRequestBody: privyclient.DetachWalletAutomationRequestBody{
				AutomationIDs: []string{"x"},
			},
			PrivyAuthorizationSignature: privyclient.String("privy-authorization-signature"),
			PrivyRequestExpiry:          privyclient.String("privy-request-expiry"),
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

func TestWalletExportWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.Export(
		context.TODO(),
		"wallet_id",
		privyclient.WalletExportParams{
			WalletExportRequestBody: privyclient.WalletExportRequestBody{
				EncryptionType:     privyclient.HpkeEncryptionHpke,
				RecipientPublicKey: "BDAZLOIdTaPycEYkgG0MvCzbIKJLli/yWkAV5yCa9yOsZ4JsrLweA5MnP8YIiY4k/RRzC+APhhO+P+Hoz/rt7Go=",
				ExportSeedPhrase:   privyclient.Bool(true),
			},
			PrivyAuthorizationSignature: privyclient.String("privy-authorization-signature"),
			PrivyRequestExpiry:          privyclient.String("privy-request-expiry"),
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

func TestWalletGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.Get(
		context.TODO(),
		"wallet_id",
		privyclient.WalletGetParams{
			IncludeArchived: privyclient.Bool(true),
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

func TestWalletGetWalletByAddressWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.GetWalletByAddress(context.TODO(), privyclient.WalletGetWalletByAddressParams{
		GetByWalletAddressRequestBody: privyclient.GetByWalletAddressRequestBody{
			Address:         "0xF1DBff66C993EE895C8cb176c30b07A559d76496",
			IncludeArchived: privyclient.Bool(true),
		},
	})
	if err != nil {
		var apierr *privyclient.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWalletRawSignWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.RawSign(
		context.TODO(),
		"wallet_id",
		privyclient.WalletRawSignParams{
			RawSignInput: privyclient.RawSignInput{
				Params: privyclient.RawSignInputParamsUnion{
					OfRawSignBytess: &privyclient.RawSignBytesParams{
						Bytes:        "0a0234ea220809701d7a17a77e04408093e981a6335a66080112620a2d747970652e676f6f676c65617069732e636f6d2f70726f746f636f6c2e5472616e73666572436f6e747261637412310a15417009bf59e27d2031a23a61e1590289fc3d21b3cd121541132b98ed6fb80a2d45f177cdef091ae2d9dc115418e80770a0bee581a633",
						Encoding:     privyclient.RawSignBytesEncodingHex,
						HashFunction: privyclient.RawSignBytesHashFunctionSha256,
					},
				},
			},
			PrivyAuthorizationSignature: privyclient.String("privy-authorization-signature"),
			PrivyIdempotencyKey:         privyclient.String("privy-idempotency-key"),
			PrivyRequestExpiry:          privyclient.String("privy-request-expiry"),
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

func TestWalletRpcWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.Rpc(
		context.TODO(),
		"wallet_id",
		privyclient.WalletRpcParams{
			WalletRpcRequestBody: privyclient.WalletRpcRequestBodyUnion{
				OfEthSendTransaction: &privyclient.EthereumSendTransactionRpcInput{
					Caip2:  "eip155:8453",
					Method: privyclient.EthereumSendTransactionRpcInputMethodEthSendTransaction,
					Params: privyclient.EthereumSendTransactionRpcInputParams{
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
								To:   privyclient.String("0x0000000000000000000000000000000000000000"),
								Type: 0,
								Value: privyclient.QuantityUnion{
									OfInt: privyclient.Int(1),
								},
							},
						},
					},
					Address:                privyclient.String("address"),
					ChainType:              privyclient.EthereumSendTransactionRpcInputChainTypeEthereum,
					ExperimentalDataSuffix: privyclient.String("string"),
					ReferenceID:            privyclient.String("x"),
					Sponsor:                privyclient.Bool(true),
					SponsorOptions: privyclient.RpcSponsorOptions{
						Asset: "string",
					},
					WalletID: privyclient.String("wallet_id"),
				},
			},
			PrivyAuthorizationSignature: privyclient.String("privy-authorization-signature"),
			PrivyIdempotencyKey:         privyclient.String("privy-idempotency-key"),
			PrivyRequestExpiry:          privyclient.String("privy-request-expiry"),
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

func TestWalletTransferWithOptionalParams(t *testing.T) {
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
	_, err := client.Wallets.Transfer(
		context.TODO(),
		"wallet_id",
		privyclient.WalletTransferParams{
			TransferRequestBody: privyclient.TransferRequestBody{
				Destination: privyclient.TokenTransferDestination{
					Address: "0xB00F0759DbeeF5E543Cc3E3B07A6442F5f3928a2",
					Asset:   privyclient.String("ousd"),
					Chain:   privyclient.String("tempo"),
				},
				Source: privyclient.TokenTransferSourceUnion{
					OfNamedTokenTransferSource: &privyclient.NamedTokenTransferSource{
						Asset:  "usdc",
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
				SlippageBps: privyclient.Int(100),
			},
			PrivyAuthorizationSignature: privyclient.String("privy-authorization-signature"),
			PrivyIdempotencyKey:         privyclient.String("privy-idempotency-key"),
			PrivyRequestExpiry:          privyclient.String("privy-request-expiry"),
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
