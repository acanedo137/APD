// Package web assembles the ArmyPubs HTTP interface. It owns top-level routing,
// embedded browser assets, health endpoints, and cross-cutting middleware for
// request identification, panic recovery, browser security, caching, and
// structured access logging while delegating feature routes to subpackages.
package web
