package main

// No Windows o app não mexe no arranjo de telas.

func displayReleased() bool { return false }
func releaseDisplay() error { return nil }
func reclaimDisplay() error { return nil }
func watchDisplays(func())  {}
