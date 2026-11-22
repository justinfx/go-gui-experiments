//go:build !js

package main

func startProbe() *probe { return startProbeNative() }
