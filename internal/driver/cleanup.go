package driver

// ScopeCleanup registers fn on the current owner of scope, a *core.Scope, as Scope.Cleanup does, and returns a function that takes it off again, after which the owner never runs fn and keeps nothing of it. core sets it; the gpu package registers each resource's Close with it, so a closed resource leaves nothing on the scope it was created under.
var ScopeCleanup func(scope any, fn func()) (remove func())

// ScopeRun runs fn synchronously with scope (a *core.Scope) as the current owner and without tracking signal reads. core sets it; the gpu package uses it so callbacks and frame loops started from an Effect stay owned by the view's scope rather than the effect's transient owner.
var ScopeRun func(scope any, fn func())
