package common

import (
	"os"
	"strconv"

	pb "github.com/Valentin-Makurin/gophkeeper/internal/proto/gen"
)

type SecretType string

const (
	LoginPass  SecretType = "login_pass"
	TextData   SecretType = "text_data"
	BinaryData SecretType = "binary_data"
	BankCard   SecretType = "bank_card"
)

func ProtoToDB(pbType pb.DataType) SecretType {
	switch pbType {
	case pb.DataType_DATA_TYPE_LOGIN_PASS:
		return LoginPass
	case pb.DataType_DATA_TYPE_TEXT:
		return TextData
	case pb.DataType_DATA_TYPE_BINARY:
		return BinaryData
	case pb.DataType_DATA_TYPE_CARD:
		return BankCard
	default:
		return TextData
	}
}

func DBToProto(dbType SecretType) pb.DataType {
	switch dbType {
	case LoginPass:
		return pb.DataType_DATA_TYPE_LOGIN_PASS
	case TextData:
		return pb.DataType_DATA_TYPE_TEXT
	case BinaryData:
		return pb.DataType_DATA_TYPE_BINARY
	case BankCard:
		return pb.DataType_DATA_TYPE_CARD
	default:
		return pb.DataType_DATA_TYPE_TEXT
	}
}

func GetEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

func GetEnvAsInt(key string, defaultValue int) int {
	if value, ok := os.LookupEnv(key); ok {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
