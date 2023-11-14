package u_future

import "sync"

// Deprecated: TODO: reidenzon - Overkill, use sync.RWMutex instead?!
// https://medium.com/trendyol-tech/race-conditions-in-golang-511314c0b85
// Future provides ability to get FutureValue for user by asynchronous go routines.
// The `Future.Set` method blocks pending `Future.Get` calls until a replacement value is determined.
// Subsequent `Future.Set` calls replace `FutureValue` for pending `Future.Get` request, even if
// given FutureCallback is faster than any previous pending FutureCallback.
// Results from old/replaced FutureCallback calls are ignored.
type Future struct {

	// chGet buffers Get requests until Set is called.
	chGet *chan FutureValue

	// chGetCount tracks pending Future.Get requests.
	chGetCount int

	// chSet buffers Set requests to block Get responses.
	chSet chan *FutureCallback

	// c is pointer to latest FutureCallback.
	c *FutureCallback

	// cInit to Set after initial Get request.
	cInit *FutureCallback

	// v is the current Get value, which can change over time... that's the point!
	v FutureValue

	// m prevents read/write race conditions.
	m sync.RWMutex
}

type FutureCallback func() FutureValue
type FutureValue interface{}

// New prepares Future for use with initial Future.Set callback.
func New(isSet bool, c FutureCallback) *Future {
	f := &Future{
		chSet: make(chan *FutureCallback),
	}
	go f.wait()
	if isSet {
		f.Set(c)
	} else {
		f.cInit = &c
	}
	return f
}

// wait is where the magic happens.
func (f *Future) wait() {

	// Wait for new/replacement FutureCallback method.
	for c := range f.chSet {

		// Start a go routine. Some callbacks take longer than others, and
		// we want to execute them in parallel... because, why wait?!
		go func(c *FutureCallback) {

			// Execute the callback... this is time consuming!
			// During execution, new FutureCallback can arrive on
			// the channel, which may have shorter execution times!
			v := (*c)()

			f.m.Lock()

			// If FutureCallback "f.c" has NOT been replaced we know
			// that "v" is the latest most-appropriate FutureValue.
			if f.c == c {

				// Clear reference to FutureCallback as it is no longer executing.
				f.c = nil

				// Set the FutureValue to what was just determined.
				f.v = v

				// Start routing to fulfil pending Get requests.
				go func(v FutureValue, ch chan FutureValue, count int) {
					for i := 0; i < count; i++ {
						ch <- v
					}
				}(v, *f.chGet, f.chGetCount)

				// Clear reference/count to the channel.
				f.chGet = nil
				f.chGetCount = 0
			}

			f.m.Unlock()

		}(c)
	}
}

// Get return FutureValue, immediately and/or when available, once.
func (f *Future) Get() FutureValue {

	c := f.cInit
	f.cInit = nil

	if c != nil {
		f.Set(*c)
	}

	if f.c == nil {
		return f.v
	}

	f.m.Lock()
	f.chGetCount++
	f.m.Unlock()

	return <-*f.chGet
}

// Set blocks Get requests until FutureCallback is executed.
func (f *Future) Set(c FutureCallback) {

	f.m.Lock()

	// Immediately set/replace FutureCallback reference.
	f.c = &c
	if f.chGet == nil {
		chGet := make(chan FutureValue)
		f.chGet = &chGet
	}

	// Sending to channel is immediate and does NOT wait.
	f.chSet <- &c

	f.m.Unlock()

	return
}
