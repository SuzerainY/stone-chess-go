use std::{env, fs, process};

use bullet_lib::{
    game::inputs::Chess768,
    nn::optimiser::AdamW,
    trainer::{
        save::SavedFormat,
        schedule::{TrainingSchedule, TrainingSteps, lr, wdl},
        settings::LocalSettings,
    },
    value::{ValueTrainerBuilder, loader},
};

const HIDDEN_SIZE: usize = 256;
const QA: i16 = 255;
const QB: i16 = 64;
const BATCH_SIZE: usize = 16_384;
const BATCHES_PER_SUPERBATCH: usize = 6_104;
const PASSES: u64 = 40;
const POSITION_BYTES: u64 = 32;
const RESULT_WEIGHT: f32 = 0.25;
const INITIAL_LR: f32 = 0.001;
const FINAL_LR: f32 = 0.001 * 0.3 * 0.3 * 0.3 * 0.3 * 0.3;
const SAVE_RATE: usize = 5;
const LOADER_THREADS: usize = 2;
const BATCH_QUEUE: usize = 32;
const USAGE: &str = "usage: stone-train <train.bin> <output dir> <scale> | stone-train eval <checkpoint dir> <scale> <file of FENs>";

struct Run {
    train: String,
    output: String,
    scale: f32,
    superbatches: usize,
}

fn superbatches(positions: u64) -> usize {
    let per_superbatch = (BATCH_SIZE * BATCHES_PER_SUPERBATCH) as u64;
    (PASSES * positions).div_ceil(per_superbatch).max(1) as usize
}

fn parse(args: &[String]) -> Result<Run, String> {
    let [_, train, output, scale] = args else {
        return Err(USAGE.to_string());
    };
    let scale: f32 = scale.parse().map_err(|e| format!("scale {scale:?}: {e}"))?;
    if !(scale.is_finite() && scale > 0.0) {
        return Err(format!("scale {scale} is not a positive number"));
    }
    let bytes = fs::metadata(train).map_err(|e| format!("{train}: {e}"))?.len();
    if bytes == 0 || bytes % POSITION_BYTES != 0 {
        return Err(format!("{train}: {bytes} bytes is not a whole number of positions"));
    }
    let superbatches = superbatches(bytes / POSITION_BYTES);
    Ok(Run { train: train.clone(), output: output.clone(), scale, superbatches })
}

macro_rules! stone_trainer {
    () => {
        ValueTrainerBuilder::default()
            .dual_perspective()
            .optimiser(AdamW)
            .inputs(Chess768)
            .save_format(&[
                SavedFormat::id("l0w").round().quantise::<i16>(QA),
                SavedFormat::id("l0b").round().quantise::<i16>(QA),
                SavedFormat::id("l1w").round().quantise::<i16>(QB),
                SavedFormat::id("l1b").round().quantise::<i16>(QA * QB),
            ])
            .loss_fn(|output, target| output.sigmoid().squared_error(target))
            .build(|builder, stm_inputs, ntm_inputs| {
                let l0 = builder.new_affine("l0", 768, HIDDEN_SIZE);
                let l1 = builder.new_affine("l1", 2 * HIDDEN_SIZE, 1);
                let stm_hidden = l0.forward(stm_inputs).screlu();
                let ntm_hidden = l0.forward(ntm_inputs).screlu();
                l1.forward(stm_hidden.concat(ntm_hidden))
            })
    };
}

fn train(run: &Run) {
    let mut trainer = stone_trainer!();

    let schedule = TrainingSchedule {
        net_id: "stone".to_string(),
        eval_scale: run.scale,
        steps: TrainingSteps {
            batch_size: BATCH_SIZE,
            batches_per_superbatch: BATCHES_PER_SUPERBATCH,
            start_superbatch: 1,
            end_superbatch: run.superbatches,
        },
        wdl_scheduler: wdl::ConstantWDL { value: RESULT_WEIGHT },
        lr_scheduler: lr::CosineDecayLR {
            initial_lr: INITIAL_LR,
            final_lr: FINAL_LR,
            final_superbatch: run.superbatches,
        },
        save_rate: SAVE_RATE,
    };

    let settings = LocalSettings {
        threads: LOADER_THREADS,
        test_set: None,
        output_directory: &run.output,
        batch_queue_size: BATCH_QUEUE,
    };

    let data_loader = loader::DirectSequentialDataLoader::new(&[run.train.as_str()]);
    trainer.run(&schedule, &settings, &data_loader);
}

fn evaluate(checkpoint: &str, scale: &str, fens: &str) -> Result<(), String> {
    let scale: f32 = scale.parse().map_err(|e| format!("scale {scale:?}: {e}"))?;
    let text = fs::read_to_string(fens).map_err(|e| format!("{fens}: {e}"))?;
    let mut trainer = stone_trainer!();
    trainer.load_from_checkpoint(checkpoint);
    for fen in text.lines() {
        println!("{fen} | {}", scale * trainer.eval(&format!("{fen} | 0 | 0.0")));
    }
    Ok(())
}

fn main() {
    let args: Vec<String> = env::args().collect();
    if let [_, mode, checkpoint, scale, fens] = &args[..]
        && mode == "eval"
    {
        if let Err(e) = evaluate(checkpoint, scale, fens) {
            eprintln!("stone-train: {e}");
            process::exit(2);
        }
        return;
    }
    match parse(&args) {
        Ok(run) => train(&run),
        Err(e) => {
            eprintln!("stone-train: {e}");
            process::exit(2);
        }
    }
}
