package main

import (
	"bytes"
	"testing"
)

func TestPathTransformFunc(t *testing.T) {
	key := "favpicture"
	pathKey  := CASPathTransformFunc(key)
	expectedFilename := "ec98be762bdbaa43977cb82fe135225259c68f08"
	expectedPathName := "ec98b/e762b/dbaa4/3977c/b82fe/13522/5259c/68f08"
	if pathKey.PathName != expectedPathName {
		t.Errorf("have %s want %s", pathKey.PathName, expectedPathName)
	}

	if pathKey.Filename != expectedFilename {
		t.Errorf("have %s want %s", pathKey.Filename, expectedFilename)
	}
}

func TestStore(t *testing.T) {
	opts := StoreOpts{
		PathTransformFunc: CASPathTransformFunc,
	}
	s := NewStore(opts)
	data := bytes.NewReader([]byte("some jpg bytes"))
	if err := s.writeStream("a photo", data); err != nil {
		t.Error(err)
	}
}
