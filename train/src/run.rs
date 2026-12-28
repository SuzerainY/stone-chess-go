use std::fs;

pub const BATCH_SIZE: usize = 16_384;
pub const BATCHES_PER_SUPERBATCH: usize = 6_104;
const PASSES: u64 = 40;
const POSITION_BYTES: u64 = 32;
const DEFAULT_RESULT_WEIGHT: f32 = 0.25;
const USAGE: &str = "usage: stone-train <train.bin> <output dir> <scale> [result weight, 0 to 1, default 0.25] \
                     | stone-train eval <checkpoint dir> <scale> <file of FENs>";

#[derive(Debug, PartialEq)]
pub struct Run {
    pub train: String,
    pub output: String,
    pub scale: f32,
    pub result_weight: f32,
    pub superbatches: usize,
}

fn superbatches(positions: u64) -> usize {
    let per_superbatch = (BATCH_SIZE * BATCHES_PER_SUPERBATCH) as u64;
    (PASSES * positions).div_ceil(per_superbatch).max(1) as usize
}

fn scale(text: &str) -> Result<f32, String> {
    let scale: f32 = text.parse().map_err(|e| format!("scale {text:?}: {e}"))?;
    if !(scale.is_finite() && scale > 0.0) {
        return Err(format!("scale {scale} is not a positive number"));
    }
    Ok(scale)
}

fn result_weight(text: Option<&String>) -> Result<f32, String> {
    let Some(text) = text else {
        return Ok(DEFAULT_RESULT_WEIGHT);
    };
    let weight: f32 = text.parse().map_err(|e| format!("result weight {text:?}: {e}"))?;
    if !(0.0..=1.0).contains(&weight) {
        return Err(format!("result weight {weight} is not between 0 and 1"));
    }
    Ok(weight)
}

fn positions(train: &str) -> Result<u64, String> {
    let bytes = fs::metadata(train).map_err(|e| format!("{train}: {e}"))?.len();
    if bytes == 0 || bytes % POSITION_BYTES != 0 {
        return Err(format!("{train}: {bytes} bytes is not a whole number of positions"));
    }
    Ok(bytes / POSITION_BYTES)
}

pub fn parse(args: &[String]) -> Result<Run, String> {
    let (train, output, scale_text, weight_text) = match args {
        [_, train, output, scale] => (train, output, scale, None),
        [_, train, output, scale, weight] => (train, output, scale, Some(weight)),
        _ => return Err(USAGE.to_string()),
    };
    let scale = scale(scale_text)?;
    let result_weight = result_weight(weight_text)?;
    let superbatches = superbatches(positions(train)?);
    Ok(Run { train: train.clone(), output: output.clone(), scale, result_weight, superbatches })
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::{env, path::PathBuf};

    struct TrainFile(PathBuf);

    impl Drop for TrainFile {
        fn drop(&mut self) {
            let _ = fs::remove_file(&self.0);
        }
    }

    fn file_of_bytes(name: &str, bytes: u64) -> TrainFile {
        let path = env::temp_dir().join(format!("stone-train-{}-{name}.bin", std::process::id()));
        fs::write(&path, vec![0u8; bytes as usize]).unwrap();
        TrainFile(path)
    }

    fn train_file(name: &str, positions: u64) -> TrainFile {
        file_of_bytes(name, positions * POSITION_BYTES)
    }

    fn args(train: &TrainFile, rest: &[&str]) -> Vec<String> {
        let mut args = vec!["stone-train".to_string(), train.0.display().to_string(), "out".to_string()];
        args.extend(rest.iter().map(|s| s.to_string()));
        args
    }

    #[test]
    fn a_run_without_a_result_weight_gives_the_result_the_default_weight() {
        let train = train_file("default", 3);
        let run = parse(&args(&train, &["400"])).unwrap();
        assert_eq!(
            run,
            Run {
                train: train.0.display().to_string(),
                output: "out".to_string(),
                scale: 400.0,
                result_weight: DEFAULT_RESULT_WEIGHT,
                superbatches: 1,
            }
        );
    }

    #[test]
    fn the_usage_names_the_default_result_weight() {
        assert!(USAGE.contains(&format!("default {DEFAULT_RESULT_WEIGHT}")));
    }

    #[test]
    fn a_result_weight_from_0_to_1_is_the_runs_weight() {
        let train = train_file("weights", 1);
        for (text, want) in [("0", 0.0), ("0.5", 0.5), ("1", 1.0), ("0.25", 0.25)] {
            assert_eq!(parse(&args(&train, &["400", text])).unwrap().result_weight, want, "weight {text}");
        }
    }

    #[test]
    fn a_result_weight_outside_0_to_1_or_not_a_number_is_refused() {
        let train = train_file("refused", 1);
        for text in ["-0.01", "1.01", "NaN", "inf", "-inf", "", "a quarter"] {
            let err = parse(&args(&train, &["400", text])).unwrap_err();
            assert!(err.starts_with("result weight"), "weight {text:?}: {err}");
        }
    }

    #[test]
    fn a_scale_that_is_not_a_positive_number_is_refused() {
        let train = train_file("scale", 1);
        for text in ["0", "-400", "NaN", "inf", "four hundred"] {
            let err = parse(&args(&train, &[text])).unwrap_err();
            assert!(err.starts_with("scale"), "scale {text:?}: {err}");
        }
    }

    #[test]
    fn too_few_or_too_many_arguments_print_the_usage() {
        let train = train_file("usage", 1);
        for rest in [&[][..], &["400", "0.25", "extra"][..]] {
            assert_eq!(parse(&args(&train, rest)).unwrap_err(), USAGE);
        }
    }

    #[test]
    fn a_training_file_that_is_empty_or_holds_part_of_a_position_is_refused() {
        let empty = train_file("empty", 0);
        assert!(parse(&args(&empty, &["400"])).unwrap_err().contains("0 bytes"));
        let part = file_of_bytes("part", POSITION_BYTES + 1);
        assert!(parse(&args(&part, &["400"])).unwrap_err().contains("33 bytes"));
    }

    #[test]
    fn every_position_is_seen_in_each_of_the_passes() {
        let per_superbatch = (BATCH_SIZE * BATCHES_PER_SUPERBATCH) as u64;
        assert_eq!(superbatches(1), 1);
        assert_eq!(superbatches(per_superbatch), PASSES as usize);
        assert_eq!(superbatches(per_superbatch + 1), PASSES as usize + 1);
        assert_eq!(superbatches(100_000_000), 40);
    }
}
