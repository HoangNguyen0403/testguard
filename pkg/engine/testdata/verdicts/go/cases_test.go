package verdictcases

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
)

func TestCartIsEmpty(t *testing.T) {
}

func TestCartCommentOnly(t *testing.T) {
	// later
}

func TestCartStringOnly(t *testing.T) {
	_ = "not empty"
}

func TestCartChecked(t *testing.T) {
	if got := add(1, 1); got != 2 {
		t.Errorf("got %d", got)
	}
}

func TestCartSkipped(t *testing.T) {
	t.Skip("later")
}

func TestCartPrints(t *testing.T) {
	fmt.Println("a")
	render()
	fmt.Println("b")
}

func TestCartNestedCall(t *testing.T) {
	process(load("a"))
}

func TestCartChain(t *testing.T) {
	newRequest().withHeader("a").send()
}

func TestCartCallback(t *testing.T) {
	withTemp(func(dir string) {
		write(dir)
	})
}

func TestCartHandleArg(t *testing.T) {
	cfg := load("a")
	runCase(t, cfg)
}

func TestCartChainHandle(t *testing.T) {
	open("a")
	newSuite().run(t)
}

func sharedCase(t *testing.T) {}

func TestCartNamedSubtest(t *testing.T) {
	open("a")
	for _, name := range names {
		t.Run(name, sharedCase)
	}
}

func TestCartHandleMethod(t *testing.T) {
	t.Log(render())
}

func TestCartPanic(t *testing.T) {
	if len(names) == 0 {
		panic("no names")
	}
}

func TestCartConversion(t *testing.T) {
	_ = []byte(readName())
}

type CartSuite struct {
	suite.Suite
}

func (s *CartSuite) TestPrepare() {
	s.prepare()
	s.T().Log("x")
}

func TestCartCarrier(t *testing.T) {
	h := newHarness(t)
	h.verifyAll()
}

func TestCartBuiltSubtest(t *testing.T) {
	dir := tempDir(t)
	t.Run("a", checkCase(dir))
}

func TestCartLocalRunner(t *testing.T) {
	run := func(t *testing.T) {
		leaf()
	}
	t.Run("a", run)
}

type Dormant struct {
	suite.Suite
}

func (*Dormant) TestA() {}

type Live struct {
	suite.Suite
}

func (*Live) TestB() {}

func TestLive(t *testing.T) {
	suite.Run(t, new(Live))
}
