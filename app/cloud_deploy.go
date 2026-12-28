package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"

	"github.com/milkeclair/sandwich/app/internal/application/update"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/signaling/provision"
)

func workerModule() (provision.Worker, error) {
	var worker provision.Worker

	reader, err := gzip.NewReader(bytes.NewReader(bundledWorker))
	if err != nil {
		return worker, err
	}

	defer func() { _ = reader.Close() }()

	err = json.NewDecoder(reader).Decode(&worker)
	if tag := update.Configured().Build; tag != "" && worker.Build != tag {
		return provision.Worker{}, errors.New("同梱版のバージョンが一致しません")
	}

	return worker, err
}

func (job cloudJob) execute(ctx context.Context, open func(string) error, report func(cloudReply)) error {
	if job.request.Action != verifyCloud {
		if err := job.deploy(ctx, open, report); err != nil {
			return err
		}
	}

	report(cloudReply{Message: "認証と受信再開の経路を確認しています。"})

	expected := ""
	if job.request.Action != verifyCloud {
		expected = update.Configured().Build
	}

	return provision.Verify(ctx, job.request.Domain, expected)
}

func (job cloudJob) deploy(ctx context.Context, open func(string) error, report func(cloudReply)) error {
	request := job.request

	site, err := provision.Plan(request.Domain, request.Emails, request.Action == "update")
	if err != nil {
		return err
	}

	if !signaling.ValidClient(request.Client) {
		return errors.New("入力した Client ID を確認してください。")
	}

	worker, err := workerModule()
	if err != nil {
		return errors.New("同梱された仲介サーバーを読み込めません。")
	}

	grant := signaling.ManagementGrant{ClientID: request.Client, Create: request.Action == createCloud}
	report(cloudReply{Message: request.permission()})

	token, err := signaling.ManagementToken(ctx, grant, open)
	if err != nil {
		return err
	}

	if save(job.file, request.Client) != nil {
		return errors.New("指定した Client ID を保存できません。")
	}

	report(cloudReply{Message: "配備先と許可条件を照合して、仲介サーバーを配備しています。", Client: &request.Client})

	return site.Deploy(ctx, token, worker)
}

func (request cloudRequest) permission() string {
	if request.Action == createCloud {
		return "新規構築には Workers Admin と Workers Routes Write が必要です。ブラウザで追加の2件も許可してください。"
	}

	return "ブラウザで Cloudflare の管理権限を許可してください。"
}
