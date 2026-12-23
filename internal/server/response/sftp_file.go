// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package response

import (
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"io"
	"net/http"
)

type SftpFile struct {
	Client      *ssh.Client
	Filename    string
	Disposition string // attachment | inline
}

func (sf SftpFile) Write(w http.ResponseWriter, _ *http.Request) error {
	defer sf.Client.Close()

	sftpClient, err := sftp.NewClient(sf.Client)
	if err != nil {
		return err
	}
	defer sftpClient.Close()

	srcFile, err := sftpClient.Open(sf.Filename)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	fileStat, err := srcFile.Stat()
	if err != nil {
		return err
	}

	writeFileHeaders(w, sf.Disposition, fileStat.Name(), fileStat.Size())
	_, err = io.Copy(w, srcFile)

	return err
}
