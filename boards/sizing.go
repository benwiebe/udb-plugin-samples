package boards

import "github.com/benwiebe/udb-plugin-library/types"

func (*DigitalClockBoard) Sizing() types.BoardSizing  { return types.BoardSizing{} }
func (*GifBoard) Sizing() types.BoardSizing           { return types.BoardSizing{} }
func (*GradientBoard) Sizing() types.BoardSizing      { return types.BoardSizing{} }
func (*ImageBoard) Sizing() types.BoardSizing         { return types.BoardSizing{} }
func (*IntervalAlertBoard) Sizing() types.BoardSizing { return types.BoardSizing{} }
func (*RainbowBoard) Sizing() types.BoardSizing       { return types.BoardSizing{} }
func (*ScrollingTextBoard) Sizing() types.BoardSizing { return types.BoardSizing{} }
func (*SingleColourBoard) Sizing() types.BoardSizing  { return types.BoardSizing{} }
