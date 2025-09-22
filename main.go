package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/davecgh/go-spew/spew"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/ws"
)

func main() {
	publicKey := "公钥key"
	privateKeyFile := "私钥key文件地址"
	to := "接收账户"
	signature := "交易hash"
	client := rpc.New(rpc.DevNet_RPC)
	//区块数据查询
	err := GetBlock(client)
	//查询账户余额
	GetAccountBalance(err, client, publicKey)
	//构造原生转账交易
	Transfer(err, client, privateKeyFile, to)
	//
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("Received termination, signaling shutdown...")
		cancel()
	}()
	// 启动事件监控
	if err := startEventListener(ctx, publicKey, signature); err != nil {
		log.Fatal(err)
	}

}

func startEventListener(ctx context.Context, publicKey string, signature string) (err error) {
	wsClient, err := ws.Connect(ctx, rpc.DevNet_WS)
	if err != nil {
		return err
	}
	defer wsClient.Close()

	//账号监听
	var accountSub *ws.AccountSubscription
	{
		pubkey, err := solana.PublicKeyFromBase58(publicKey)
		if err != nil {
			return err
		}
		accountSub, err = wsClient.AccountSubscribe(pubkey, rpc.CommitmentFinalized)
		if err != nil {
			return err
		}
		defer accountSub.Unsubscribe()
	}
	//交易监听
	var signatureSub *ws.SignatureSubscription
	{
		sig := solana.MustSignatureFromBase58(signature)
		signatureSub, err = wsClient.SignatureSubscribe(sig, rpc.CommitmentFinalized)
		if err != nil {
			return err
		}
		defer signatureSub.Unsubscribe()
	}

	for {
		accountGot, err := accountSub.Recv(ctx)
		if err != nil {
			return err
		}
		spew.Dump(accountGot)

		signatureGot, err := signatureSub.Recv(ctx)
		if err != nil {
			return err
		}
		spew.Dump(signatureGot)
	}
}

// Transfer 构造原生转账交易
func Transfer(err error, client *rpc.Client, privateKeyFile string, to string) {
	//构造原生交易
	privateKey, err := solana.PrivateKeyFromSolanaKeygenFile(privateKeyFile)
	if err != nil {
		panic(err)
	}
	toAddress := solana.MustPublicKeyFromBase58(to)
	lamports := uint64(10000)

	recent, err := client.GetLatestBlockhash(context.TODO(), rpc.CommitmentFinalized)
	if err != nil {
		panic(err)
	}
	tx, err := solana.NewTransaction(
		[]solana.Instruction{system.NewTransferInstruction(lamports, privateKey.PublicKey(), toAddress).Build()},
		recent.Value.Blockhash,
		solana.TransactionPayer(privateKey.PublicKey()),
	)
	if err != nil {
		panic(err)
	}
	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if privateKey.PublicKey().Equals(key) {
			return &privateKey
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	sig, err := client.SendTransaction(context.TODO(), tx)
	if err != nil {
		panic(err)
	}
	spew.Dump(sig)
}

// GetAccountBalance 查询账户余额
func GetAccountBalance(err error, client *rpc.Client, publicKey string) {
	//查询账户余额
	pubkey := solana.MustPublicKeyFromBase58(publicKey)
	balanceResp, err := client.GetBalance(context.TODO(), pubkey, rpc.CommitmentFinalized)
	if err != nil {
		panic(err)
	}
	fmt.Println("账户余额：", balanceResp.Value)
}

// GetBlock 区块数据查询
func GetBlock(client *rpc.Client) error {
	blockResp, err := client.GetRecentBlockhash(context.TODO(), rpc.CommitmentFinalized)
	if err != nil {
		panic(err)
	}
	fmt.Println("区块hash：", blockResp.Value.Blockhash)
	return err
}
