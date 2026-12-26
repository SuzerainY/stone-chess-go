use std::{env, fs, process};

use bullet_lib::game::formats::bulletformat::ChessBoard;

const HIDDEN_SIZE: usize = 256;
const QA: i32 = 255;
const QB: i32 = 64;
const INPUTS: usize = 768;
const USAGE: &str = "usage: reference <quantised.bin> <scale> <file of FENs>";

struct Network {
    feature_weights: Vec<[i16; HIDDEN_SIZE]>,
    feature_bias: [i16; HIDDEN_SIZE],
    output_weights: [i16; 2 * HIDDEN_SIZE],
    output_bias: i16,
}

fn read_i16s(bytes: &[u8], at: &mut usize, out: &mut [i16]) {
    for v in out.iter_mut() {
        *v = i16::from_le_bytes([bytes[*at], bytes[*at + 1]]);
        *at += 2;
    }
}

fn load(bytes: &[u8]) -> Network {
    let mut at = 0;
    let mut net = Network {
        feature_weights: vec![[0; HIDDEN_SIZE]; INPUTS],
        feature_bias: [0; HIDDEN_SIZE],
        output_weights: [0; 2 * HIDDEN_SIZE],
        output_bias: 0,
    };
    for column in net.feature_weights.iter_mut() {
        read_i16s(bytes, &mut at, column);
    }
    read_i16s(bytes, &mut at, &mut net.feature_bias);
    read_i16s(bytes, &mut at, &mut net.output_weights);
    let mut bias = [0i16; 1];
    read_i16s(bytes, &mut at, &mut bias);
    net.output_bias = bias[0];
    net
}

fn screlu(x: i16) -> i32 {
    let y = i32::from(x).clamp(0, QA);
    y * y
}

fn evaluate(net: &Network, board: ChessBoard, scale: i32) -> i32 {
    let mut us = net.feature_bias;
    let mut them = net.feature_bias;
    for (piece, square) in board {
        let c = usize::from(piece & 8 > 0);
        let pc = 64 * usize::from(piece & 7);
        let sq = usize::from(square);
        let stm = [0, 384][c] + pc + sq;
        let ntm = [384, 0][c] + pc + (sq ^ 56);
        for (v, w) in us.iter_mut().zip(&net.feature_weights[stm]) {
            *v = v.wrapping_add(*w);
        }
        for (v, w) in them.iter_mut().zip(&net.feature_weights[ntm]) {
            *v = v.wrapping_add(*w);
        }
    }
    let mut output: i32 = 0;
    for (&input, &weight) in us.iter().zip(&net.output_weights[..HIDDEN_SIZE]) {
        output = output.wrapping_add(screlu(input).wrapping_mul(i32::from(weight)));
    }
    for (&input, &weight) in them.iter().zip(&net.output_weights[HIDDEN_SIZE..]) {
        output = output.wrapping_add(screlu(input).wrapping_mul(i32::from(weight)));
    }
    output /= QA;
    output += i32::from(net.output_bias);
    output *= scale;
    output /= QA * QB;
    output
}

fn main() {
    let args: Vec<String> = env::args().collect();
    let [_, net, scale, fens] = &args[..] else {
        eprintln!("{USAGE}");
        process::exit(2);
    };
    let net = load(&fs::read(net).expect("read the net"));
    let scale: i32 = scale.parse().expect("an integer scale");
    for fen in fs::read_to_string(fens).expect("read the FENs").lines() {
        let board: ChessBoard = format!("{fen} | 0 | 0.0").parse().expect("bullet parses the FEN");
        println!("{fen} | {}", evaluate(&net, board, scale));
    }
}
