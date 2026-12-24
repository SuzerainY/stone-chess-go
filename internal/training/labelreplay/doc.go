// Package labelreplay searches a sample of a labelled self-play run's labels
// again, so the test run can tell what the hard node cap costs before
// labelling starts. It is a tool package: the engine never imports it.
//
// A Plan counts the run's labels, and those the cap cut, in a first reading,
// then draws in a second a uniform sample of about Want labels and of about
// WantCut cut labels. Each label's draw comes from chess.NumberedSplitMix of
// the seed, changed by its game's kind and fork ply, and its game's number
// and ply, so the sample is a pure function of the run and the seed, and a
// label can be in both samples.
//
// A Replayer searches each drawn label's position as the run did: from a
// cleared table, with the run's hard and soft node limits and table size.
// Every search must give the label's score, depth and cut flag and the
// game's move, or Replay returns ErrNotReproduced, because the rest of the
// report would describe another search. Over the uniform sample it reports
// the mean and median nodes a label took. Each cut label is then searched
// again with the soft limit alone, so the depth the cap cut can finish, up
// to FinishNodes: it reports how many finished, and of those how often the
// score moved by more than MovedScore centipawns or the best move changed,
// and how often the finished search found a mate, by whether the side to
// move mates or is mated. For every cut label it also reports how often the
// game ended in checkmate within MateHorizon plies, by the same sign. The
// searches run on a pool of workers, each with its own searcher, and the
// report is the same for any number of them.
package labelreplay
