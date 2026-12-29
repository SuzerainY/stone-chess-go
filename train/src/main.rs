mod run;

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
use run::{BATCH_SIZE, BATCHES_PER_SUPERBATCH, Run};

const HIDDEN_SIZE: usize = 256;
const QA: i16 = 255;
const QB: i16 = 64;
const INITIAL_LR: f32 = 0.001;
const FINAL_LR: f32 = 0.001 * 0.3 * 0.3 * 0.3 * 0.3 * 0.3;
const SAVE_RATE: usize = 5;
const LOADER_THREADS: usize = 2;
const BATCH_QUEUE: usize = 32;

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
    println!(
        "stone-train: result weight {}, scale {}, {} superbatches",
        run.result_weight, run.scale, run.superbatches
    );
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
        wdl_scheduler: wdl::ConstantWDL { value: run.result_weight },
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
    match run::parse(&args) {
        Ok(run) => train(&run),
        Err(e) => {
            eprintln!("stone-train: {e}");
            process::exit(2);
        }
    }
}
