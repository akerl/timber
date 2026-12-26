//revive:disable-next-line:package-naming
package log

type panicCatcher struct{}

func (panicCatcher) Catch(err error) {
	panic(err)
}
