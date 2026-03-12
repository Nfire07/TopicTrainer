CREATE DATABASE topicTrainer;

USE topicTrainer;

CREATE USER 'topicTrainerUser'@'localhost' IDENTIFIED BY '#t0picTr4iner';

GRANT SELECT,UPDATE,INSERT ON topicTrainer.* TO 'topicTrainerUser'@'localhost';

FLUSH PRIVILEGES;

CREATE TABLE test(
    id_test INT PRIMARY KEY AUTO_INCREMENT,
    topic TEXT NOT NULL,
    response TEXT NOT NULL,
    mark INT NOT NULL,
    started_in DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    finished_in DATETIME NULL,
    CHECK (mark BETWEEN 0 AND 100)
);

CREATE TABLE correction(
    id_correction INT PRIMARY KEY AUTO_INCREMENT,
    fk_test INT NOT NULL,
    content TEXT NOT NULL,
    correction_index INT NOT NULL,
    FOREIGN KEY (fk_test) REFERENCES test(id_test) ON DELETE CASCADE
);

INSERT INTO test (topic, response, mark)
VALUES ('The Impact of AI on Education', 'This is a sample essay response', 85);

INSERT INTO correction (fk_test, content, correction_index)
VALUES (1, 'Fix spelling mistake in first sentence', 0),
       (1, 'Improve clarity of second paragraph', 1);