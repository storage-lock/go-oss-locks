package oss_locks

import (
	"context"
	"fmt"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	oss_storage "github.com/storage-lock/go-oss-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
)

// 本文件补齐 T4 审查发现的透传缺口：oss-locks 之前只能靠包级
// SetDefaultTimeProvider 换时间源，无法按工厂实例指定 KeyPrefix 或显式覆盖
// TimeProvider。
//
// 注意：工厂按 bucket 指针（或 endpoint+bucket 字符串）单例缓存，第一次初始化
// 后 storageOptions 不再生效；想换参数请先 ShutdownAllFactories 再重建。

// GetOSSLockFactoryByClientWithStorageOptions 与 GetOSSLockFactoryByClient 相同，
// 可额外指定底层 OSSStorageOptions。storageOptions 为 nil 时等价于旧入口。
//
// storageOptions 的 ConnectionManager 会被强制替换为「复用入参 bucket」的连接管理器，
// BucketName 为空时取 bucket.BucketName；其余字段按调用方传入的值生效。
func GetOSSLockFactoryByClientWithStorageOptions(ctx context.Context, bucket *oss.Bucket, storageOptions *oss_storage.OSSStorageOptions) (*storage_lock_factory.StorageLockFactory[*oss.Bucket], error) {
	if storageOptions == nil {
		return GetOSSLockFactoryByClient(ctx, bucket)
	}
	if bucket == nil {
		return nil, fmt.Errorf("bucket can not nil")
	}
	return ossClientBeanFactory.GetOrInit(ctx, bucket, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*oss.Bucket], error) {
		cm := &bucketConnectionManager{bucket: bucket}
		storageOptions.SetConnectionManager(cm)
		if storageOptions.BucketName == "" {
			storageOptions.SetBucketName(bucket.BucketName)
		}
		storage, err := newOSSStorage(ctx, storageOptions)
		if err != nil {
			return nil, err
		}
		return storage_lock_factory.NewStorageLockFactory[*oss.Bucket](storage, nil), nil
	})
}

// NewOSSLockByClientWithStorageOptions 从已有 OSS Bucket + 底层 Storage 选项 + 锁选项创建锁。
func NewOSSLockByClientWithStorageOptions(ctx context.Context, bucket *oss.Bucket, lockId string, storageOptions *oss_storage.OSSStorageOptions, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := GetOSSLockFactoryByClientWithStorageOptions(ctx, bucket, storageOptions)
	if err != nil {
		return nil, err
	}
	if options == nil {
		return factory.CreateLock(lockId)
	}
	if options.LockId == "" {
		options.LockId = lockId
	}
	return factory.CreateLockWithOptions(options)
}

// GetOSSLockFactoryByEndpointWithStorageOptions 与 GetOSSLockFactoryByEndpoint 相同，
// 可额外指定底层 OSSStorageOptions。storageOptions 为 nil 时等价于旧入口。
func GetOSSLockFactoryByEndpointWithStorageOptions(ctx context.Context, config *EndpointConfig, storageOptions *oss_storage.OSSStorageOptions) (*storage_lock_factory.StorageLockFactory[*oss.Bucket], error) {
	if storageOptions == nil {
		return GetOSSLockFactoryByEndpoint(ctx, config)
	}
	if config == nil {
		return nil, fmt.Errorf("config can not nil")
	}
	cacheKey := config.Endpoint + "/" + config.BucketName
	return ossEndpointBeanFactory.GetOrInit(ctx, cacheKey, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*oss.Bucket], error) {
		cm := oss_storage.NewOSSConnectionManagerFromEndpoint(config.Endpoint, config.AccessKeyID, config.AccessKeySecret, config.BucketName)
		storageOptions.SetConnectionManager(cm)
		if storageOptions.BucketName == "" {
			storageOptions.SetBucketName(config.BucketName)
		}
		storage, err := newOSSStorage(ctx, storageOptions)
		if err != nil {
			return nil, err
		}
		return storage_lock_factory.NewStorageLockFactory[*oss.Bucket](storage, nil), nil
	})
}

// NewOSSLockByEndpointWithStorageOptions 从端点配置 + 底层 Storage 选项 + 锁选项创建锁。
func NewOSSLockByEndpointWithStorageOptions(ctx context.Context, config *EndpointConfig, lockId string, storageOptions *oss_storage.OSSStorageOptions, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := GetOSSLockFactoryByEndpointWithStorageOptions(ctx, config, storageOptions)
	if err != nil {
		return nil, err
	}
	if options == nil {
		return factory.CreateLock(lockId)
	}
	if options.LockId == "" {
		options.LockId = lockId
	}
	return factory.CreateLockWithOptions(options)
}
